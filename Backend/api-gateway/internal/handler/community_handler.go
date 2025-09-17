package handler

import (
	"context"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/Acad600-TPA/WEB-DO-242/backend/api-gateway/internal/client"
	pb "github.com/Acad600-TPA/WEB-DO-242/backend/api-gateway/proto"
	"github.com/Acad600-TPA/WEB-DO-242/backend/api-gateway/utils"
	"github.com/gin-gonic/gin"
)

type CommunityHandler struct{}

func NewCommunityHandler() *CommunityHandler {
    client.InitCommunityClient()
    return &CommunityHandler{}
}

// CreateCommunity creates a new community
// @Summary Create a new community
// @Description Create a new community by providing name, description, icon, banner, categories, and rules
// @Accept json
// @Produce json
// @Param body body proto.CreateCommunityRequest true "Request Body for Creating Community"
// @Success 200 {object} proto.CreateCommunityResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.CreateCommunityResponse
// @Router /communities [post]
func (h *CommunityHandler) CreateCommunity(c *gin.Context) {
	// var req pb.CreateCommunityRequest
	// if err := c.ShouldBindJSON(&req); err != nil {
	// 	c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	// 	return
	// }

	var iconURL, bannerURL string
    var categories []string
	var err error
	
    user_id := c.PostForm("user_id")
    name := c.PostForm("name")
    description := c.PostForm("description")
    rules := c.PostForm("rules")

	categoriesStr := c.PostForm("categories")
	cleanedString := cleanPollOptions(categoriesStr)
	categories = strings.Split(cleanedString, ",") 

	iconFile, _ := c.FormFile("icon")
    bannerFile, _ := c.FormFile("banner")

	if iconFile != nil {
		ext := filepath.Ext(iconFile.Filename)
		if ext == "" {
			ext = ".png" 
		}
		randomString := generateRandomString(8)  
		path := "profile_pictures/" + randomString + "Community" + ext

		iconURL, err = utils.UploadFileToSupabase(iconFile, "profile-pictures", path)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload profile picture"})
			return
		}
	}

    if bannerFile != nil {
        ext := filepath.Ext(bannerFile.Filename)
        if ext == "" {
            ext = ".png"
        }
        randomString := generateRandomString(8)  
        path := "banners/" + randomString + "Community" + ext

        bannerURL, err = utils.UploadFileToSupabase(bannerFile, "banners", path)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload banner"})
            return
        }
    }

	req := &pb.CreateCommunityRequest{
		Name: 	   name,
		Description: description,
		Icon: 	iconURL,
		Banner: bannerURL,
		Rules:   rules,
		UserId:   user_id,
		Categories: categories,
	}

	res, _ := client.CommunityClient.CreateCommunity(context.Background(), req)
	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}

// GetAllCommunity retrieves all communities
// @Summary Get all communities
// @Description Get all communities in the system
// @Accept json
// @Produce json
// @Success 200 {object} proto.GetAllCommunityResponse
// @Failure 500 {object} proto.GetAllCommunityResponse
// @Router /communities [get]
func (h *CommunityHandler) GetAllCommunity(c *gin.Context) {
	req := &pb.GetAllCommunityRequest{}
	res, _ := client.CommunityClient.GetAllCommunity(context.Background(), req)
	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}
	c.JSON(http.StatusOK, res)
}

// GetCommunity retrieves a community by its ID
// @Summary Get a community by ID
// @Description Get a specific community by its ID
// @Accept json
// @Produce json
// @Param communityid path string true "Community ID"
// @Success 200 {object} proto.GetCommunityResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.GetCommunityResponse
// @Router /communities/{communityid} [get]
func (h *CommunityHandler) GetCommunity(c *gin.Context) {
	communityID := c.Param("communityid")
	req := &pb.GetCommunityRequest{CommunityId: communityID}
	res, _ := client.CommunityClient.GetCommunity(context.Background(), req)
	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}
	c.JSON(http.StatusOK, res)
}


// GetUserCommunity retrieves all communities a user is part of
// @Summary Get all communities a user is part of
// @Description Get all communities for a user based on user ID
// @Accept json
// @Produce json
// @Param userid path string true "User ID"
// @Success 200 {object} proto.GetUserCommunityResponse
// @Failure 500 {object} proto.GetUserCommunityResponse
// @Router /user-communities/{userid} [get]
func (h *CommunityHandler) GetUserCommunity(c *gin.Context) {
	userID := c.Param("userid")
	req := &pb.GetUserCommunityRequest{UserId: userID}
	res, _ := client.CommunityClient.GetUserCommunity(context.Background(), req)
	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}
	c.JSON(http.StatusOK, res)
}

// AddCommunityParticipant adds a participant to a community
// @Summary Add a participant to a community
// @Description Add a user as a participant in a community
// @Accept json
// @Produce json
// @Param body body proto.AddCommunityParticipantRequest true "Request Body for Adding Participant"
// @Success 200 {object} proto.AddCommunityParticipantResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.AddCommunityParticipantResponse
// @Router /communities/participants [post]
func (h *CommunityHandler) AddCommunityParticipant(c *gin.Context) {
	var req pb.AddCommunityParticipantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, _ := client.CommunityClient.AddCommunityParticipant(context.Background(), &req)
	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}

// RemoveCommunityParticipant removes a participant from a community
// @Summary Remove a participant from a community
// @Description Remove a user as a participant in a community
// @Accept json
// @Produce json
// @Param communityid path string true "Community ID"
// @Param userid path string true "User ID"
// @Success 200 {object} proto.RemoveCommunityParticipantResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.RemoveCommunityParticipantResponse
// @Router /communities/participants/{communityid}/{userid} [delete]
func (h *CommunityHandler) RemoveCommunityParticipant(c *gin.Context) {
	communityID := c.Param("communityid")
	userID := c.Param("userid")
	req := &pb.RemoveCommunityParticipantRequest{CommunityId: communityID, UserId: userID}
	res, _ := client.CommunityClient.RemoveCommunityParticipant(context.Background(), req)
	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}

// GetCommunityParticipant retrieves a participant from a community
// @Summary Get a participant from a community
// @Description Retrieve a participant from a community by community ID and user ID
// @Accept json
// @Produce json
// @Param communityid path string true "Community ID"
// @Param userid path string true "User ID"
// @Success 200 {object} proto.GetCommunityParticipantResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.GetCommunityParticipantResponse
// @Router /communities/participants/{communityid}/{userid} [get]
func (h *CommunityHandler) GetCommunityParticipant(c *gin.Context) {
	communityID := c.Param("communityid")
	userID := c.Param("userid")
	req := &pb.GetCommunityParticipantRequest{CommunityId: communityID, UserId: userID}
	res, _ := client.CommunityClient.GetCommunityParticipant(context.Background(), req)
	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}

// GetAllCommunityParticipant retrieves all participants from a community
// @Summary Get all participants from a community
// @Description Retrieve all participants from a specific community
// @Accept json
// @Produce json
// @Param communityid path string true "Community ID"
// @Success 200 {object} proto.GetAllCommunityParticipantResponse
// @Failure 500 {object} proto.GetAllCommunityParticipantResponse
// @Router /communities/participants/{communityid} [get]
func (h *CommunityHandler) GetAllCommunityParticipant(c *gin.Context) {
	communityID := c.Param("communityid")
	req := &pb.GetAllCommunityParticipantRequest{CommunityId: communityID}
	res, _ := client.CommunityClient.GetAllCommunityParticipant(context.Background(), req)
	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}

// SetRole sets the role for a community participant
// @Summary Set a role for a participant
// @Description Set a specific role for a user in a community
// @Accept json
// @Produce json
// @Param body body proto.SetRoleRequest true "Request Body for Setting Role"
// @Success 200 {object} proto.SetRoleResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.SetRoleResponse
// @Router /communities/participants/role [patch]
func (h *CommunityHandler) SetRole(c *gin.Context) {
	var req pb.SetRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, _ := client.CommunityClient.SetRole(context.Background(), &req)
	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}

// CountAllParticipant counts all participants in a community
// @Summary Count all participants in a community
// @Description Count the total number of participants in a community
// @Accept json
// @Produce json
// @Param communityid path string true "Community ID"
// @Success 200 {object} proto.CountAllParticipantResponse
// @Failure 500 {object} proto.CountAllParticipantResponse
// @Router /communities/participants/count/{communityid} [get]
func (h *CommunityHandler) CountAllParticipant(c *gin.Context) {
	communityID := c.Param("communityid")
	req := &pb.CountAllParticipantRequest{CommunityId: communityID}
	res, _ := client.CommunityClient.CountAllParticipant(context.Background(), req)
	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}

// CountParticipantByRole counts participants in a community by role
// @Summary Count participants in a community by role
// @Description Count the number of participants with a specific role in a community
// @Accept json
// @Produce json
// @Param communityid path string true "Community ID"
// @Param role path string true "Role"
// @Success 200 {object} proto.CountParticipantByRoleResponse
// @Failure 500 {object} proto.CountParticipantByRoleResponse
// @Router /communities/participants/count/role/{communityid}/{role} [get]
func (h *CommunityHandler) CountParticipantByRole(c *gin.Context) {
	communityID := c.Param("communityid")
	role := c.Param("role")
	req := &pb.CountParticipantByRoleRequest{CommunityId: communityID, Role: role}
	res, _ := client.CommunityClient.CountParticipantByRole(context.Background(), req)
	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *CommunityHandler) CreateCategory(c *gin.Context) {
	var req pb.CreateCommunityCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, _ := client.CommunityClient.CreateCommunityCategory(context.Background(), &req)
	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *CommunityHandler) UpdateCategory(c *gin.Context) {
	var req pb.UpdateCommunityCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, _ := client.CommunityClient.UpdateCommunityCategory(context.Background(), &req)
	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *CommunityHandler) GetAllCategory(c *gin.Context) {
	var req pb.EmptyRequestCommunity

	res, _ := client.CommunityClient.GetCommunityCategories(context.Background(), &req)
	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *CommunityHandler) DeleteCategory(c *gin.Context) {
	category := c.Param("category")
	req := &pb.DeleteCommunityCategoryRequest{Category: category}

	res, _ := client.CommunityClient.DeleteCommunityCategory(context.Background(), req)
	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *CommunityHandler) ApproveCommunity(c *gin.Context) {
	communityID := c.Param("communityid")
	req := &pb.ApproveCommunityRequest{CommunityId: communityID}

	res, _ := client.CommunityClient.ApproveCommunity(context.Background(), req)
	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *CommunityHandler) RejectCommunity(c *gin.Context) {
	communityID := c.Param("communityid")
	req := &pb.RejectCommunityRequest{CommunityId: communityID}

	res, _ := client.CommunityClient.RejectCommunity(context.Background(), req)
	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}