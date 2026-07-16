package auth_interceptor

import (
	"context"
	"strings"

	"go.opentelemetry.io/otel/trace"

	"github.com/dionisius77/dorm/access"
	"github.com/golang-jwt/jwt/v4"
	otelCodes "go.opentelemetry.io/otel/codes"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"

	authopt "go-clean-architecture/lib/proto/auth-options"
)

type (
	ClaimsType string
	contextKey string
)

const claimsContextKey contextKey = "claims"

const (
	ClaimsAdmin    ClaimsType = "admin"
	ClaimsWManager ClaimsType = "warehouse_manager"
	ClaimsViewer   ClaimsType = "viewer"
)

func UnaryAuthMultiClaimsInterceptor(
	secret string,
	requiredRoles []string,
	expected []ClaimsType,
) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		parts := strings.Split(info.FullMethod, "/")
		if len(parts) != 3 {
			return nil, status.Errorf(codes.Internal, "Invalid method format")
		}
		svcName, methodName := parts[1], parts[2]
		authRequired := true
		var authRole []string
		var authPermissions []string
		var authModules []string

		fullSvcName := protoreflect.FullName(svcName)
		sd, err := protoregistry.GlobalFiles.FindDescriptorByName(fullSvcName)
		if err == nil {
			if svcDesc, ok := sd.(protoreflect.ServiceDescriptor); ok {
				m := svcDesc.Methods().ByName(protoreflect.Name(methodName))
				if m != nil {
					opts := m.Options()
					if opts != nil && proto.HasExtension(opts, authopt.E_Auth) {
						ext := proto.GetExtension(opts, authopt.E_Auth)
						if authOpt, ok := ext.(*authopt.Auth); ok {
							authRequired = authOpt.GetAuthRequired()
							authRole = authOpt.GetRoles()
							authPermissions = authOpt.GetPermissions()
							authModules = authOpt.GetModules()
						}
					}
				}
			}
		}

		md, _ := metadata.FromIncomingContext(ctx)
		authHeader := md["authorization"]

		hasToken := len(authHeader) > 0
		tokenString := ""
		if hasToken {
			tokenString = strings.TrimSpace(authHeader[0])
			if strings.HasPrefix(strings.ToLower(tokenString), "bearer ") {
				tokenString = strings.TrimSpace(tokenString[7:])
			} else {
				tokenString = ""
				hasToken = false
			}
		}

		if !authRequired {
			return handler(ctx, req)
		}

		var lastErr error = status.Errorf(codes.Unauthenticated, "Invalid or expired token")

		allowedRoles := expectedRoleSet(expected)

		claimsMap := jwt.MapClaims{}
		token, err := jwt.ParseWithClaims(tokenString, claimsMap, func(token *jwt.Token) (interface{}, error) {
			return []byte(secret), nil
		})
		if err == nil && token.Valid {
			claims := newClaims(claimsMap)
			if claims.Role() == "" {
				if fallback := resolveFallbackRole(allowedRoles, authRole, requiredRoles); fallback != "" {
					claims.ensureRole(fallback)
				}
			}

			role := claims.Role()
			if len(allowedRoles) > 0 && !allowedRoles[strings.ToLower(role)] {
				lastErr = status.Errorf(codes.PermissionDenied, "role %s not allowed", role)
			} else {
				ctx = context.WithValue(ctx, claimsContextKey, claims)

				if len(authPermissions) > 0 && len(authModules) > 0 {
					if !claims.HasAnyDeclaredPermission(authPermissions, authModules) {
						lastErr = status.Errorf(codes.PermissionDenied, "permission denied")
					} else {
						return passDORMAccess(ctx, handler, req, claims)
					}
				} else if len(authRole) > 0 {
					if err := mustHaveRole(claims, authRole...); err != nil {
						lastErr = err
					} else {
						return passDORMAccess(ctx, handler, req, claims)
					}
				} else {
					return passDORMAccess(ctx, handler, req, claims)
				}
			}
		} else {
			lastErr = status.Errorf(codes.Unauthenticated, "Invalid or expired token")
		}

		if lastErr != nil {
			if span := trace.SpanFromContext(ctx); span != nil {
				span.RecordError(lastErr)
				span.SetStatus(otelCodes.Error, lastErr.Error())
			}
		}

		return nil, lastErr
	}
}

func passDORMAccess(
	ctx context.Context,
	handler grpc.UnaryHandler,
	req interface{},
	claims *Claims,
) (interface{}, error) {
	ctx = access.WithContext(ctx, access.Context{
		UserID:    claims.UserID(),
		CompanyID: claims.CompanyID(),
	})
	return handler(ctx, req)
}

func expectedRoleSet(expected []ClaimsType) map[string]bool {
	if len(expected) == 0 {
		return nil
	}

	set := make(map[string]bool, len(expected))
	for _, exp := range expected {
		if exp == "" {
			continue
		}
		role := strings.ToLower(string(exp))
		set[role] = true
	}

	return set
}

func resolveFallbackRole(allowedRoles map[string]bool, authRoles []string, requiredRoles []string) string {
	if len(allowedRoles) == 1 {
		for role := range allowedRoles {
			return role
		}
	}

	if len(authRoles) == 1 {
		return strings.ToLower(authRoles[0])
	}

	if len(requiredRoles) == 1 {
		return strings.ToLower(requiredRoles[0])
	}

	return ""
}
