package handler

import (
	"context"

	"github.com/Acad600-TPA/WEB-DO-242/backend/community-service/internal/service"
	pb "github.com/Acad600-TPA/WEB-DO-242/backend/community-service/proto"
)

type CommunityHandler struct {
    pb.UnimplementedCommunityServiceServer
    service *service.CommunityService
}

func NewCommunityHandler(service *service.CommunityService) *CommunityHandler {
    return &CommunityHandler{service: service}
}


func (h *CommunityHandler) CreateCommunity(ctx context.Context, req *pb.CreateCommunityRequest) (*pb.CreateCommunityResponse, error) {
    res, _ := h.service.CreateCommunity(ctx, req)

    return res, nil
}

func (h *CommunityHandler) GetAllCommunity(ctx context.Context, req *pb.GetAllCommunityRequest) (*pb.GetAllCommunityResponse, error) {
    res, _ := h.service.GetAllCommunity(ctx, req)

    return res, nil
}

func (h *CommunityHandler) GetCommunity(ctx context.Context, req *pb.GetCommunityRequest) (*pb.GetCommunityResponse, error) {
    res, _ := h.service.GetCommunity(ctx, req)

    return res, nil
}

func (h *CommunityHandler) GetUserCommunity(ctx context.Context, req *pb.GetUserCommunityRequest) (*pb.GetUserCommunityResponse, error) {
    res, _ := h.service.GetUserCommunity(ctx, req)

    return res, nil
}

func (h *CommunityHandler) AddCommunityParticipant(ctx context.Context, req *pb.AddCommunityParticipantRequest) (*pb.AddCommunityParticipantResponse, error) {
    res, _ := h.service.AddCommunityParticipant(ctx, req)

    return res, nil
}

func (h *CommunityHandler) RemoveCommunityParticipant(ctx context.Context, req *pb.RemoveCommunityParticipantRequest) (*pb.RemoveCommunityParticipantResponse, error) {
    res, _ := h.service.RemoveCommunityParticipant(ctx, req)

    return res, nil
}

func (h *CommunityHandler) GetCommunityParticipant(ctx context.Context, req *pb.GetCommunityParticipantRequest) (*pb.GetCommunityParticipantResponse, error) {
    res, _ := h.service.GetCommunityParticipant(ctx, req)

    return res, nil
}

func (h *CommunityHandler) GetAllCommunityParticipant(ctx context.Context, req *pb.GetAllCommunityParticipantRequest) (*pb.GetAllCommunityParticipantResponse, error) {
    res, _ := h.service.GetAllCommunityParticipant(ctx, req)

    return res, nil
}

func (h *CommunityHandler) SetRole(ctx context.Context, req *pb.SetRoleRequest) (*pb.SetRoleResponse, error) {
    res, _ := h.service.SetRole(ctx, req)

    return res, nil
}

func (h *CommunityHandler) CountAllParticipant(ctx context.Context, req *pb.CountAllParticipantRequest) (*pb.CountAllParticipantResponse, error) {
    res, _ := h.service.CountAllParticipant(ctx, req)

    return res, nil
}

func (h *CommunityHandler) CountParticipantByRole(ctx context.Context, req *pb.CountParticipantByRoleRequest) (*pb.CountParticipantByRoleResponse, error) {
    res, _ := h.service.CountParticipantByRole(ctx, req)

    return res, nil
}

func (h *CommunityHandler) GetCommunityCategories(ctx context.Context, req *pb.EmptyRequestCommunity) (*pb.GetCommunityCategoriesResponse, error) {
    res, _ := h.service.GetCommunityCategories(ctx)

    return res, nil
}

func (h *CommunityHandler) UpdateCommunityCategory(ctx context.Context, req *pb.UpdateCommunityCategoryRequest) (*pb.BaseResponseCommunity, error) {
    res, _ := h.service.UpdateCommunityCategory(ctx, req)

    return res, nil
}

func (h *CommunityHandler) DeleteCommunityCategory(ctx context.Context, req *pb.DeleteCommunityCategoryRequest) (*pb.BaseResponseCommunity, error) {
    res, _ := h.service.DeleteCommunityCategory(ctx, req)

    return res, nil
}

func (h *CommunityHandler) CreateCommunityCategory(ctx context.Context, req *pb.CreateCommunityCategoryRequest) (*pb.BaseResponseCommunity, error) {
    res, _ := h.service.CreateCommunityCategory(ctx, req)

    return res, nil
}

func (h *CommunityHandler) ApproveCommunity(ctx context.Context, req *pb.ApproveCommunityRequest) (*pb.BaseResponseCommunity, error) {
    res, _ := h.service.ApproveCommunity(ctx, req)

    return res, nil
}

func (h *CommunityHandler) RejectCommunity(ctx context.Context, req *pb.RejectCommunityRequest) (*pb.BaseResponseCommunity, error) {
    res, _ := h.service.RejectCommunity(ctx, req)

    return res, nil
}