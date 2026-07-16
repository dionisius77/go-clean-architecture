package xmodule

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"

	"go-clean-architecture/lib/helper/auth_interceptor"
	"go-clean-architecture/lib/helper/error_handler"
	"go-clean-architecture/lib/helper/rename_grpc_span"
	pb "go-clean-architecture/lib/proto/grpcpb"
	"go-clean-architecture/services/__SERVICE__/config"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/otel"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/reflection"
)

func StartGRPCServer(cfg config.Config, d Dependencies) {
	addr := fmt.Sprintf("0.0.0.0:%d", cfg.GrpcPort)

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		logrus.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
		grpc.ChainUnaryInterceptor(
			auth_interceptor.UnaryAuthMultiClaimsInterceptor(
				cfg.JwtSecret,
				nil,
				[]auth_interceptor.ClaimsType{},
			),
			rename_grpc_span.RenameGRPCSpan(),
		),
	)

	pb.Register__SERVICE_PASCAL__ServiceV1Server(grpcServer, d.handler)
	reflection.Register(grpcServer)

	logrus.Infof("gRPC server listening on %s", addr)
	if err := grpcServer.Serve(listener); err != nil {
		logrus.Fatalf("failed to serve gRPC: %v", err)
	}
}

func StartRESTServer(cfg config.Config) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	mux := runtime.NewServeMux(
		runtime.WithErrorHandler(error_handler.CustomHTTPError),
		runtime.WithIncomingHeaderMatcher(func(key string) (string, bool) {
			key = strings.ToLower(key)
			if key == "authorization" || key == "traceparent" {
				return key, true
			}
			return key, false
		}),
		runtime.WithMetadata(func(ctx context.Context, req *http.Request) metadata.MD {
			md := metadata.New(nil)
			if tp := req.Header.Get("traceparent"); tp != "" {
				md.Set("traceparent", tp)
			}
			if auth := req.Header.Get("authorization"); auth != "" {
				md.Set("authorization", auth)
			}
			return md
		}),
	)

	opts := []grpc.DialOption{
		grpc.WithInsecure(),
		grpc.WithStatsHandler(
			otelgrpc.NewClientHandler(
				otelgrpc.WithPropagators(otel.GetTextMapPropagator()),
			),
		),
	}

	grpcEndpoint := fmt.Sprintf("0.0.0.0:%d", cfg.GrpcPort)
	if err := pb.Register__SERVICE_PASCAL__ServiceV1HandlerFromEndpoint(ctx, mux, grpcEndpoint, opts); err != nil {
		logrus.Fatalf("failed to register handler: %v", err)
	}

	rootMux := http.NewServeMux()
	if cfg.Env == "dev" {
		rootMux.Handle("/__SERVICE__/swagger-ui/", http.StripPrefix("/__SERVICE__/swagger-ui/", http.FileServer(http.Dir("./services/__SERVICE__/swagger-ui"))))
		rootMux.Handle("/__SERVICE__/swagger/", http.StripPrefix("/__SERVICE__/swagger/", http.FileServer(http.Dir("./services/__SERVICE__/swagger"))))
	}
	rootMux.Handle("/", mux)
	tracer := otel.Tracer(cfg.ServiceName)

	dynamicTracingHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		methodName := r.URL.Path

		ctx, span := tracer.Start(ctx, methodName)
		defer span.End()

		r = r.WithContext(ctx)
		rootMux.ServeHTTP(w, r)
	})

	addr := fmt.Sprintf("0.0.0.0:%d", cfg.RestPort)
	logrus.Infof("HTTP server (gRPC-Gateway + SwaggerUI) listening on %s", addr)

	finalHandler := withCORS(dynamicTracingHandler)

	if err := http.ListenAndServe(addr, finalHandler); err != nil {
		logrus.Fatalf("failed to serve HTTP: %v", err)
	}
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, traceparent")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Credentials", "true")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
