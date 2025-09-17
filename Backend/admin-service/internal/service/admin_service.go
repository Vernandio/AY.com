package service

import (
	"context"

	"github.com/Acad600-TPA/WEB-DO-242/backend/admin-service/internal/model"
	"github.com/Acad600-TPA/WEB-DO-242/backend/admin-service/internal/repository"
	"github.com/Acad600-TPA/WEB-DO-242/backend/admin-service/internal/utils"
	pb "github.com/Acad600-TPA/WEB-DO-242/backend/admin-service/proto"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type AdminService struct {
	premiumRepo *repository.PremiumRequestRepository
	reportRepo   *repository.ReportRequestRepository
	cache *redis.Client
}

func NewAdminService(premiumRepo *repository.PremiumRequestRepository, reportRepo *repository.ReportRequestRepository, cache *redis.Client) *AdminService {
    return &AdminService{
		premiumRepo: premiumRepo,
		reportRepo: reportRepo,
        cache: cache,
    }
}


func (s *AdminService) CreatePremium(ctx context.Context, req *pb.CreatePremiumRequest) (*pb.BaseResponse) {
	key, err := utils.GetEncryptionKey()
	if err != nil {
		utils.Logger.Error("Failed to load encryption key:", zap.Error(err))
		return &pb.BaseResponse{
			Success: false,
			Message: "Encryption key error",
		}
	}

	encryptedCard, err := utils.Encrypt(req.IdentityCard, key)
	if err != nil {
		utils.Logger.Error("Encryption failed:", zap.Error(err))
		return &pb.BaseResponse{
			Success: false,
			Message: "Failed to encrypt identity card",
		}
	}

	premiumRequest := &model.PremiumRequest{
		ID: uuid.New().String(),
		UserID: req.UserId,
		Reason: req.Reason,
		Face: req.Face,
		Status: "Pending",
		IdentityCard: encryptedCard,
	}

    err = s.premiumRepo.CreatePremiumRequest(ctx, premiumRequest);

	if err != nil {
		utils.Logger.Error("Failed to create premium request:", zap.Error(err))
		return &pb.BaseResponse{
			Success:  false,
			Message: "Failed to create premium request",
		}
	}

	utils.Logger.Info("Premium request created successfully", zap.String("user_id", req.UserId))
	return &pb.BaseResponse{
		Success:  true,
		Message: "Premium request created successfully",
	}
}

func (s *AdminService) CreateReport(ctx context.Context, req *pb.CreateReportRequest) (*pb.BaseResponse) {

	reportRequest := &model.ReportRequest{
		ID: uuid.New().String(),
		ReporterID: req.ReporterId,
		ReportedID: req.ReportedId,
		Reason:     req.Reason,
		Status:     "Pending",
	}

    err := s.reportRepo.CreateReportRequest(ctx, reportRequest);

	if err != nil {
		utils.Logger.Error("Failed to create report request:", zap.Error(err))
		return &pb.BaseResponse{
			Success:  false,
			Message: "Failed to create report request",
		}
	}

	utils.Logger.Info("Report request created successfully", zap.String("reported_id", req.ReportedId))
	return &pb.BaseResponse{
		Success:  true,
		Message: "Report request created successfully",
	}
}

func (s *AdminService) UpdatePremium(ctx context.Context, req *pb.UpdatePremiumStatusRequest) (*pb.BaseResponse) {
    err := s.premiumRepo.UpdateStatus(ctx, req.Id, req.Status);

	if err != nil {
		utils.Logger.Error("Failed to update premium request:", zap.Error(err))
		return &pb.BaseResponse{
			Success:  false,
			Message: "Failed to create premium request",
		}
	}

	utils.Logger.Info("Premium request updated successfully", zap.String("user_id", req.Id))
	return &pb.BaseResponse{
		Success:  true,
		Message: "Premium request created successfully",
	}
}

func (s *AdminService) UpdateReport(ctx context.Context, req *pb.UpdateReportStatusRequest) (*pb.BaseResponse) {
    err := s.reportRepo.UpdateStatus(ctx, req.Id, req.Status);

	if err != nil {
		utils.Logger.Error("Failed to update report request:", zap.Error(err))
		return &pb.BaseResponse{
			Success:  false,
			Message: "Failed to create report request",
		}
	}

	utils.Logger.Info("Report request updated successfully", zap.String("user_id", req.Id))
	return &pb.BaseResponse{
		Success:  true,
		Message: "Report request created successfully",
	}
}

func (s *AdminService) GetAllPremium(ctx context.Context) (*pb.GetAllPremiumResponse) {
    premiumRequest, err := s.premiumRepo.GetAllPremiumRequests(ctx);

	if err != nil {
		utils.Logger.Error("Failed to get premium request:", zap.Error(err))
		return &pb.GetAllPremiumResponse{
			Success:  false,
			Message: "Failed to get premium request",
		}
	}

	var pbPremiums []*pb.PremiumRequest
    for _, premium := range premiumRequest {
        pbPremium := &pb.PremiumRequest{
			Id: premium.ID,
			UserId: premium.UserID,
			Reason: premium.Reason,
			Face: premium.Face,
			Status: premium.Status,
			IdentityCard: premium.IdentityCard,
        }
        pbPremiums = append(pbPremiums, pbPremium)
    }

	utils.Logger.Info("Retrieved premium request successfully")
	return &pb.GetAllPremiumResponse{
		Success:  true,
		Message: "Retrieved premium request successfully",
		Requests: pbPremiums,
	}
}

func (s *AdminService) GetAllReport(ctx context.Context) (*pb.GetAllReportResponse) {
    reportRequest, err := s.reportRepo.GetAllReportRequests(ctx);

	if err != nil {
		utils.Logger.Error("Failed to get report request:", zap.Error(err))
		return &pb.GetAllReportResponse{
			Success:  false,
			Message: "Failed to get report request",
		}
	}

	var pbReports []*pb.ReportRequest
    for _, report := range reportRequest {
        pbReport := &pb.ReportRequest{
			Id: report.ID,
			ReporterId: report.ReporterID,
			ReportedId: report.ReportedID,
			Reason: report.Reason,
			Status: report.Status,
        }
        pbReports = append(pbReports, pbReport)
    }

	utils.Logger.Info("Retrieved report request successfully")
	return &pb.GetAllReportResponse{
		Success:  true,
		Message: "Retrieved report request successfully",
		Requests: pbReports,
	}
}