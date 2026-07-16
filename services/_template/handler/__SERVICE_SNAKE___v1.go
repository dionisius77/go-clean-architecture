package handler

import (
	"context"

	pb "go-clean-architecture/lib/proto/grpcpb"
	"go-clean-architecture/services/__SERVICE__/app/usecase/__SERVICE_SNAKE___usecase"
)

type handler struct {
	pb.Unimplemented__SERVICE_PASCAL__ServiceV1Server
	usecase __SERVICE_SNAKE___usecase.UseCase
}

func New(uc __SERVICE_SNAKE___usecase.UseCase) pb.__SERVICE_PASCAL__ServiceV1Server {
	return &handler{usecase: uc}
}

func (h *handler) HealthCheck(ctx context.Context, req *pb.__SERVICE_PASCAL__HealthCheckRequest) (*pb.__SERVICE_PASCAL__HealthCheckResponse, error) {
	res, err := h.usecase.HealthCheck(ctx, req.GetSource())
	if err != nil {
		return nil, err
	}

	return &pb.__SERVICE_PASCAL__HealthCheckResponse{
		Status:  res.Status,
		Message: res.Message,
	}, nil
}
