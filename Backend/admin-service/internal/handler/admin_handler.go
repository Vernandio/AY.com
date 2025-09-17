package handler

import (
	"context"

	"github.com/Acad600-TPA/WEB-DO-242/backend/admin-service/internal/service"
	pb "github.com/Acad600-TPA/WEB-DO-242/backend/admin-service/proto"
)

type AdminHandler struct {
    pb.UnimplementedAdminServiceServer
    service *service.AdminService
}

func NewAdminHandler(service *service.AdminService) *AdminHandler {
    return &AdminHandler{service: service}
}

func (h *AdminHandler) CreatePremium(ctx context.Context, req *pb.CreatePremiumRequest) (*pb.BaseResponse, error) {
    res := h.service.CreatePremium(ctx, req)

    return res, nil
}

func (h *AdminHandler) CreateReport(ctx context.Context, req *pb.CreateReportRequest) (*pb.BaseResponse, error) {
    res := h.service.CreateReport(ctx, req)

    return res, nil
}

func (h *AdminHandler) GetAllPremium(ctx context.Context, req *pb.EmptyRequestAdmin) (*pb.GetAllPremiumResponse, error) {
    res := h.service.GetAllPremium(ctx)

    return res, nil
}

func (h *AdminHandler) GetAllReport(ctx context.Context, req *pb.EmptyRequestAdmin) (*pb.GetAllReportResponse, error) {
    res := h.service.GetAllReport(ctx)

    return res, nil
}

func (h *AdminHandler) UpdatePremium(ctx context.Context, req *pb.UpdatePremiumStatusRequest) (*pb.BaseResponse, error) {
    res := h.service.UpdatePremium(ctx, req)

    return res, nil
}

func (h *AdminHandler) UpdateReport(ctx context.Context, req *pb.UpdateReportStatusRequest) (*pb.BaseResponse, error) {
    res := h.service.UpdateReport(ctx, req)

    return res, nil
}