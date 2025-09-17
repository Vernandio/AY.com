package service

import (
	"context"

	"github.com/Acad600-TPA/WEB-DO-242/backend/community-service/internal/model"
	"github.com/Acad600-TPA/WEB-DO-242/backend/community-service/internal/repository"
	"github.com/Acad600-TPA/WEB-DO-242/backend/community-service/internal/utils"
	pb "github.com/Acad600-TPA/WEB-DO-242/backend/community-service/proto"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type CommunityService struct {
    community_repo *repository.CommunityRepository
	community_participant_repo *repository.CommunityParticipantRepository
	category_repo *repository.CategoryRepository
	cache *redis.Client
}

func NewCommunityService(community_repo *repository.CommunityRepository, community_participant_repo *repository.CommunityParticipantRepository, category_repo *repository.CategoryRepository, cache *redis.Client) *CommunityService {
    return &CommunityService{
		community_repo: community_repo,
		community_participant_repo: community_participant_repo,
		category_repo: category_repo,
        cache: cache,
    }
}

func (s *CommunityService) CreateCommunity(ctx context.Context, req *pb.CreateCommunityRequest) (*pb.CreateCommunityResponse, error) {
	communityID := uuid.New().String()
	community := &model.Community{
		ID:          communityID,
		Name:        req.Name,
		Description: req.Description,
		Icon:        req.Icon,
		Banner:      req.Banner,
		Categories:  req.Categories,
		Rules:       req.Rules,
	}

	err := s.community_repo.CreateCommunity(ctx, community)
	if err != nil {
		utils.Logger.Error("Failed to create community: ", zap.Error(err))
		return &pb.CreateCommunityResponse{
			Success: false,
			Message: "Failed to create community",
		}, nil
	}

	participant := &model.CommunityParticipant{
		CommunityID: communityID,
		UserID:      req.UserId,
		Role:        "Creator",
	}

	err = s.community_participant_repo.CreateParticipant(ctx, participant)

	return &pb.CreateCommunityResponse{
		Success: true,
		Message: "Community created successfully",
	}, nil
}

func (s *CommunityService) GetAllCommunity(ctx context.Context, req *pb.GetAllCommunityRequest) (*pb.GetAllCommunityResponse, error) {
	communities, err := s.community_repo.GetAllCommunity(ctx)
	if err != nil {
		utils.Logger.Error("Failed to get all communities: ", zap.Error(err))
		return &pb.GetAllCommunityResponse{
			Success: false,
			Message: "Failed to get communities",
		}, nil
	}

	var communityProtos []*pb.Community
	for _, community := range communities {
		communityPb := &pb.Community{
			Id:          community.ID,
			Name:        community.Name,
			Description: community.Description,
			Icon:        community.Icon,
			Banner:      community.Banner,
			Categories:  community.Categories,
			Rules:       community.Rules,
			CreatedAt:   community.CreatedAt.String(),
			Review:      community.Review,
		}
		communityProtos = append(communityProtos, communityPb)
	}

	return &pb.GetAllCommunityResponse{
		Success:   true,
		Message:   "Communities retrieved successfully",
		Communities: communityProtos,
	}, nil
}

func (s *CommunityService) GetCommunity(ctx context.Context, req *pb.GetCommunityRequest) (*pb.GetCommunityResponse, error) {
	community, err := s.community_repo.GetCommunityByID(ctx, req.CommunityId)
	if err != nil {
		utils.Logger.Error("Failed to get community: ", zap.Error(err))
		return &pb.GetCommunityResponse{
			Success: false,
			Message: "Failed to get community",
		}, nil
	}

	communityPb := &pb.Community{
		Id:          community.ID,
		Name:        community.Name,
		Description: community.Description,
		Icon:        community.Icon,
		Banner:      community.Banner,
		Categories:  community.Categories,
		Rules:       community.Rules,
		CreatedAt:   community.CreatedAt.String(),
		Review:      community.Review,
	}

	return &pb.GetCommunityResponse{
		Success:  true,
		Message:  "Community retrieved successfully",
		Community: communityPb,
	}, nil
}

func (s *CommunityService) GetUserCommunity(ctx context.Context, req *pb.GetUserCommunityRequest) (*pb.GetUserCommunityResponse, error) {
	communities, err := s.community_repo.GetUserCommunity(ctx, req.UserId)
	if err != nil {
		utils.Logger.Error("Failed to get user communities: ", zap.Error(err))
		return &pb.GetUserCommunityResponse{
			Success: false,
			Message: "Failed to get user communities",
		}, nil
	}

	var communityProtos []*pb.Community
	for _, community := range communities {
		communityPb := &pb.Community{
			Id:          community.ID,
			Name:        community.Name,
			Description: community.Description,
			Icon:        community.Icon,
			Banner:      community.Banner,
			Categories:  community.Categories,
			Rules:       community.Rules,
			CreatedAt:   community.CreatedAt.String(),
			Review:      community.Review,
		}
		communityProtos = append(communityProtos, communityPb)
	}

	return &pb.GetUserCommunityResponse{
		Success:    true,
		Message:    "User communities retrieved successfully",
		Communities: communityProtos,
	}, nil
}

func (s *CommunityService) AddCommunityParticipant(ctx context.Context, req *pb.AddCommunityParticipantRequest) (*pb.AddCommunityParticipantResponse, error) {
	participant := &model.CommunityParticipant{
		CommunityID: req.CommunityId,
		UserID:      req.UserId,
		Role:        "Member",
	}

	err := s.community_participant_repo.CreateParticipant(ctx, participant)
	if err != nil {
		utils.Logger.Error("Failed to add participant: ", zap.Error(err))
		return &pb.AddCommunityParticipantResponse{
			Success: false,
			Message: "Failed to add participant",
		}, nil
	}

	return &pb.AddCommunityParticipantResponse{
		Success: true,
		Message: "Participant added successfully",
	}, nil
}

func (s *CommunityService) RemoveCommunityParticipant(ctx context.Context, req *pb.RemoveCommunityParticipantRequest) (*pb.RemoveCommunityParticipantResponse, error) {
	err := s.community_participant_repo.DeleteParticipant(ctx, req.CommunityId, req.UserId)
	if err != nil {
		utils.Logger.Error("Failed to remove participant: ", zap.Error(err))
		return &pb.RemoveCommunityParticipantResponse{
			Success: false,
			Message: "Failed to remove participant",
		}, nil
	}

	return &pb.RemoveCommunityParticipantResponse{
		Success: true,
		Message: "Participant removed successfully",
	}, nil
}

func (s *CommunityService) GetCommunityParticipant(ctx context.Context, req *pb.GetCommunityParticipantRequest) (*pb.GetCommunityParticipantResponse, error) {
	participant, err := s.community_participant_repo.GetParticipant(ctx, req.CommunityId, req.UserId)
	if err != nil {
		utils.Logger.Error("Failed to get participant: ", zap.Error(err))
		return &pb.GetCommunityParticipantResponse{
			Success: false,
			Message: "Failed to get participant",
		}, nil
	}

	return &pb.GetCommunityParticipantResponse{
		Success: true,
		Message: "Participant retrieved successfully",
		Participant: &pb.CommunityParticipant{
			CommunityId: participant.CommunityID,
			UserId:      participant.UserID,
			Role:        participant.Role,
			JoinedAt:    participant.JoinedAt.String(),
		},
	}, nil
}

func (s *CommunityService) GetAllCommunityParticipant(ctx context.Context, req *pb.GetAllCommunityParticipantRequest) (*pb.GetAllCommunityParticipantResponse, error) {
	participants, err := s.community_participant_repo.GetAllParticipants(ctx, req.CommunityId)
	if err != nil {
		utils.Logger.Error("Failed to get all participants: ", zap.Error(err))
		return &pb.GetAllCommunityParticipantResponse{
			Success: false,
			Message: "Failed to get participants",
		}, nil
	}

	var participantProtos []*pb.CommunityParticipant
	for _, participant := range participants {
		participantProtos = append(participantProtos, &pb.CommunityParticipant{
			CommunityId: participant.CommunityID,
			UserId:      participant.UserID,
			Role:        participant.Role,
			JoinedAt:    participant.JoinedAt.String(),
		})
	}

	return &pb.GetAllCommunityParticipantResponse{
		Success:    true,
		Message:    "Participants retrieved successfully",
		Participants: participantProtos,
	}, nil
}

func (s *CommunityService) SetRole(ctx context.Context, req *pb.SetRoleRequest) (*pb.SetRoleResponse, error) {
	err := s.community_participant_repo.SetRole(ctx, req.CommunityId, req.UserId, req.Role)
	if err != nil {
		utils.Logger.Error("Failed to set role: ", zap.Error(err))
		return &pb.SetRoleResponse{
			Success: false,
			Message: "Failed to set role",
		}, nil
	}

	return &pb.SetRoleResponse{
		Success: true,
		Message: "Role set successfully",
	}, nil
}

func (s *CommunityService) CountAllParticipant(ctx context.Context, req *pb.CountAllParticipantRequest) (*pb.CountAllParticipantResponse, error) {
	count, err := s.community_participant_repo.CountParticipants(ctx, req.CommunityId)
	if err != nil {
		utils.Logger.Error("Failed to count participants: ", zap.Error(err))
		return &pb.CountAllParticipantResponse{
			Success: false,
			Message: "Failed to count participants",
		}, nil
	}

	return &pb.CountAllParticipantResponse{
		Success: true,
		Message: "Participants count retrieved successfully",
		Count:  count,
	}, nil
}

func (s *CommunityService) CountParticipantByRole(ctx context.Context, req *pb.CountParticipantByRoleRequest) (*pb.CountParticipantByRoleResponse, error) {
	count, err := s.community_participant_repo.CountParticipantsByRole(ctx, req.CommunityId, req.Role)
	if err != nil {
		utils.Logger.Error("Failed to count participants by role: ", zap.Error(err))
		return &pb.CountParticipantByRoleResponse{
			Success: false,
			Message: "Failed to count participants by role",
		}, nil
	}

	return &pb.CountParticipantByRoleResponse{
		Success: true,
		Message: "Participants by role count retrieved successfully",
		Count:   count,
	}, nil
}

func (s *CommunityService) GetCommunityCategories(ctx context.Context) (*pb.GetCommunityCategoriesResponse, error) {
	categories, err := s.category_repo.GetAllCategories(ctx)
	if err != nil {
		utils.Logger.Error("Failed to get community categories: ", zap.Error(err))
		return &pb.GetCommunityCategoriesResponse{
			Success: false,
			Message: "Failed to get community categories",
		}, nil
	}

	var titles []string
	for _, category := range categories {
		titles = append(titles, category.Title)
	}

	return &pb.GetCommunityCategoriesResponse{
		Success:    true,
		Message:    "Community categories retrieved successfully",
		Categories: titles,
	}, nil
}

func (s *CommunityService) UpdateCommunityCategory(ctx context.Context, req *pb.UpdateCommunityCategoryRequest) (*pb.BaseResponseCommunity, error) {
	err := s.category_repo.UpdateCategoryTitle(ctx, req.OldCategory, req.NewCategory)
	if err != nil {
		utils.Logger.Error("Failed to update community category: ", zap.Error(err))
		return &pb.BaseResponseCommunity{
			Success: false,
			Message: "Failed to update community category",
		}, nil
	}

	return &pb.BaseResponseCommunity{
		Success: true,
		Message: "Community category updated successfully",
	}, nil
}

func (s *CommunityService) DeleteCommunityCategory(ctx context.Context, req *pb.DeleteCommunityCategoryRequest) (*pb.BaseResponseCommunity, error) {
	err := s.category_repo.DeleteCategory(ctx, req.Category)
	if err != nil {
		utils.Logger.Error("Failed to delete community category: ", zap.Error(err))
		return &pb.BaseResponseCommunity{
			Success: false,
			Message: "Failed to delete community category",
		}, nil
	}

	return &pb.BaseResponseCommunity{
		Success: true,
		Message: "Community category deleted successfully",
	}, nil
}

func (s *CommunityService) CreateCommunityCategory(ctx context.Context, req *pb.CreateCommunityCategoryRequest) (*pb.BaseResponseCommunity, error) {
	category := &model.Category{
		Title: req.Category,
	}

	err := s.category_repo.CreateCategory(ctx, category)
	if err != nil {
		utils.Logger.Error("Failed to create community category: ", zap.Error(err))
		return &pb.BaseResponseCommunity{
			Success: false,
			Message: "Failed to create community category",
		}, nil
	}

	return &pb.BaseResponseCommunity{
		Success: true,
		Message: "Community category created successfully",
	}, nil
}

func (s *CommunityService) ApproveCommunity(ctx context.Context, req *pb.ApproveCommunityRequest) (*pb.BaseResponseCommunity, error) {
	err := s.community_repo.ApproveCommunity(ctx, req.CommunityId)
	if err != nil {
		utils.Logger.Error("Failed to approve community: ", zap.Error(err))
		return &pb.BaseResponseCommunity{
			Success: false,
			Message: "Failed to approve community",
		}, nil
	}

	return &pb.BaseResponseCommunity{
		Success: true,
		Message: "Community approved successfully",
	}, nil
}

func (s *CommunityService) RejectCommunity(ctx context.Context, req *pb.RejectCommunityRequest) (*pb.BaseResponseCommunity, error) {
	err := s.community_repo.RejectCommunity(ctx, req.CommunityId)
	if err != nil {
		utils.Logger.Error("Failed to reject community: ", zap.Error(err))
		return &pb.BaseResponseCommunity{
			Success: false,
			Message: "Failed to reject community",
		}, nil
	}

	return &pb.BaseResponseCommunity{
		Success: true,
		Message: "Community rejected successfully",
	}, nil
}