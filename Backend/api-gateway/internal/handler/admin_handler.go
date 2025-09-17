package handler

import (
	"context"
	"net/http"
	"path/filepath"

	"github.com/Acad600-TPA/WEB-DO-242/backend/api-gateway/internal/client"
	pb "github.com/Acad600-TPA/WEB-DO-242/backend/api-gateway/proto"
	"github.com/Acad600-TPA/WEB-DO-242/backend/api-gateway/utils"
	"github.com/gin-gonic/gin"
)

type AdminHandler struct{}

func NewAdminHandler() *AdminHandler {
    client.InitAdminClient()
    return &AdminHandler{}
}

func (h *AdminHandler) CreatePremiumRequest(c *gin.Context) {
	// var req pb.CreateCommunityRequest
	// if err := c.ShouldBindJSON(&req); err != nil {
	// 	c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	// 	return
	// }

	var faceURL string
	var err error
	
    user_id := c.PostForm("user_id")
    reason := c.PostForm("reason")
	identityCard := c.PostForm("identity_card")

	faceFile, _ := c.FormFile("face")

	if faceFile != nil {
		ext := filepath.Ext(faceFile.Filename)
		if ext == "" {
			ext = ".png" 
		}

		randomString := generateRandomString(8)  
		path := "profile_pictures/" + randomString + "Premium" + ext

		faceURL, err = utils.UploadFileToSupabase(faceFile, "profile-pictures", path)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload profile picture"})
			return
		}
	}

	req := &pb.CreatePremiumRequest{
		UserId: user_id,
		Reason: reason,
		Face:  faceURL,
		IdentityCard: identityCard,
	}

	res, _ := client.AdminClient.CreatePremium(context.Background(), req)
	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *AdminHandler) CreateReportRequest(c *gin.Context) {
	var req pb.CreateReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, _ := client.AdminClient.CreateReport(context.Background(), &req)
	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *AdminHandler) GetPremiumRequest(c *gin.Context) {
	res, err := client.AdminClient.GetAllPremium(context.Background(), &pb.EmptyRequestAdmin{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get premium requests"})
		return
	}

	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *AdminHandler) GetReportRequest(c *gin.Context) {
	res, err := client.AdminClient.GetAllReport(context.Background(), &pb.EmptyRequestAdmin{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get report requests"})
		return
	}

	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *AdminHandler) UpdatePremiumRequest(c *gin.Context) {
	var req pb.UpdatePremiumStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, _ := client.AdminClient.UpdatePremium(context.Background(), &req)
	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *AdminHandler) UpdateReportRequest(c *gin.Context) {
	var req pb.UpdateReportStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, _ := client.AdminClient.UpdateReport(context.Background(), &req)
	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}