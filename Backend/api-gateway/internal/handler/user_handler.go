package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"

	"github.com/Acad600-TPA/WEB-DO-242/backend/api-gateway/internal/client"
	pb "github.com/Acad600-TPA/WEB-DO-242/backend/api-gateway/proto"
	"github.com/Acad600-TPA/WEB-DO-242/backend/api-gateway/utils"
	"github.com/dpapathanasiou/go-recaptcha"
	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

var oauth2Config oauth2.Config
var oauth2StateString = "randomstate"

func init() {
	// clientID := os.Getenv("GOOGLE_CLIENT_ID")
	// clientSecret := os.Getenv("GOOGLE_CLIENT_SECRET")
	// redirectURL := os.Getenv("GOOGLE_REDIRECT_URL")

	oauth2Config = oauth2.Config{
		ClientID:     "982143673604-15u491hud4m7bfg5phk4ftjgs9gtcj2j.apps.googleusercontent.com",
		ClientSecret: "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",
		RedirectURL:  "http://localhost:8080/callback",
		Scopes:       []string{"openid", "profile", "email"},
		Endpoint:     google.Endpoint,
	}
}

type UserHandler struct{}

func NewUserHandler() *UserHandler {
    client.InitUserClient()
    return &UserHandler{}
}

// Google godoc
// @Summary Google OAuth login/register
// @Description Logs in the user with Google OAuth2
// @Tags users
// @Router /google [get]
func (h *UserHandler) Google(c *gin.Context) {
	url := oauth2Config.AuthCodeURL(oauth2StateString, oauth2.AccessTypeOffline)
	c.Redirect(http.StatusFound, url)
}

// GoogleCallback godoc
// @Summary Google OAuth2 callback
// @Description Handles the callback from Google after authentication
// @Tags users
// @Router /callback [get]
func (h *UserHandler) GoogleCallback(c *gin.Context) {
	code := c.DefaultQuery("code", "")
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Code is required"})
		return
	}

	token, err := oauth2Config.Exchange(context.Background(), code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	client := oauth2Config.Client(context.Background(), token)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v1/userinfo?alt=json")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer resp.Body.Close()

	var userInfo struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Email string `json:"email"`
        Picture  string `json:"picture"`
	}
    
	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

    query := url.Values{}
    query.Set("google_id", userInfo.ID)
    query.Set("name", userInfo.Name)
    query.Set("email", userInfo.Email)
    query.Set("picture", userInfo.Picture)

    successURL := fmt.Sprintf("http://localhost:4173/?%s", query.Encode())
    c.Redirect(http.StatusFound, successURL)
}

// Login godoc
// @Summary Login an existing user
// @Description Authenticate user with email, password, and captcha token
// @Tags users
// @Accept json
// @Produce json
// @Param login body proto.LoginRequest true "Login credentials"
// @Success 200 {object} proto.LoginResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 401 {object} swag_model.ErrorResponse
// @Router /login [post]
func (h *UserHandler) Login(c *gin.Context) {
    var req pb.LoginRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    if req.GoogleId == ""{
        if req.CaptchaToken == "" {
            c.JSON(http.StatusBadRequest, gin.H{"error": "Missing reCAPTCHA token"})
            return
        }

        var RecaptchaSecret = os.Getenv("RECAPTCHA_SECRET")
        valid, err := recaptcha.Confirm(RecaptchaSecret, req.CaptchaToken)
        
        if err != nil || !valid {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "reCAPTCHA validation failed"})
            return
        }
    }

    res, _ := client.UserClient.Login(context.Background(), &req)
    if res.Success == false {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// Register godoc
// @Summary Register a new user
// @Description Create a new user account by email, password, and other details
// @Tags users
// @Accept json
// @Produce json
// @Param register body proto.RegisterRequest true "Register Info"
// @Success 200 {object} proto.RegisterResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} swag_model.ErrorResponse
// @Router /register [post]
func (h *UserHandler) Register(c *gin.Context) {
    // var req pb.RegisterRequest
	var profilePicURL, bannerURL string
	var err error

    name := c.PostForm("name")
	username := c.PostForm("username")
	email := c.PostForm("email")
	password := c.PostForm("password")
	gender := c.PostForm("gender")
	dateOfBirth := c.PostForm("date_of_birth")
	securityQuestion := c.PostForm("security_question")
	securityAnswer := c.PostForm("security_answer")
	recaptchaResponse := c.PostForm("recaptcha_response")
	profilePicURL = c.PostForm("profile_url")
	googleId := c.PostForm("google_id")
	subscribe := c.PostForm("subscribe")

    profilePicFile, _ := c.FormFile("profile_picture")
    bannerFile, _ := c.FormFile("banner")

    fmt.Println("Profile Picture File:", profilePicFile)

    if profilePicFile != nil {
        ext := filepath.Ext(profilePicFile.Filename)
        if ext == "" {
            ext = ".png" 
        }
        randomString := generateRandomString(8)  
        path := "profile_pictures/" + randomString + email + ext

        profilePicURL, err = utils.UploadFileToSupabase(profilePicFile, "profile-pictures", path)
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
        path := "banners/" + randomString + email + ext

        bannerURL, err = utils.UploadFileToSupabase(bannerFile, "banners", path)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload banner"})
            return
        }
    }

	req := &pb.RegisterRequest{
		Name:              name,
		Username:          username,
		Email:             email,
		Password:          password,
		Gender:            gender,
		DateOfBirth:       dateOfBirth,
		ProfilePicture:    profilePicURL,
		Banner:            bannerURL,
		SecurityQuestion:  securityQuestion,
		SecurityAnswer:    securityAnswer,
		Subscribe:         (subscribe == "true"),
		RecaptchaResponse: recaptchaResponse,
        GoogleId:          googleId,
	}

    if req.RecaptchaResponse == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Missing reCAPTCHA token"})
        return
    }

    var RecaptchaSecret = os.Getenv("RECAPTCHA_SECRET")
    valid, err := recaptcha.Confirm(RecaptchaSecret, req.RecaptchaResponse)
    
    if err != nil || !valid {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "reCAPTCHA validation failed"})
        return
    }

    res, _ := client.UserClient.Register(context.Background(), req)
    if res.Success == false {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// EditProfile godoc
// @Summary Edit user profile
// @Description Allows users to edit their profile details
// @Tags users
// @Accept json
// @Produce json
// @Param profile body proto.EditProfileRequest true "Profile edit info"
// @Success 200 {object} proto.EditProfileResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} swag_model.ErrorResponse
// @Router /edit-profile [post]
func (h *UserHandler) EditProfile(c *gin.Context) {
	var profilePicURL, bannerURL string
	var err error

    userId := c.PostForm("user_id")
    name := c.PostForm("name")
	username := c.PostForm("username")
	email := c.PostForm("email")
	securityQuestion := c.PostForm("security_question")
	securityAnswer := c.PostForm("security_answer")
	oldPassword := c.PostForm("old_password")
	newPassword := c.PostForm("new_password")
	gender := c.PostForm("gender")
	bio := c.PostForm("bio")
	dateOfBirth := c.PostForm("date_of_birth")

    profilePicFile, _ := c.FormFile("profile_picture")
    bannerFile, _ := c.FormFile("banner")

    if profilePicURL != ""{
        if profilePicFile != nil {
            ext := filepath.Ext(profilePicFile.Filename)
            if ext == "" {
                ext = ".png" 
            }
            randomString := generateRandomString(8)  
            path := "profile_pictures/" + randomString + email + ext

            profilePicURL, err = utils.UploadFileToSupabase(profilePicFile, "profile-pictures", path)
            if err != nil {
                c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload profile picture"})
                return
            }
        }
    }

    if bannerFile != nil {
        ext := filepath.Ext(bannerFile.Filename)
        if ext == "" {
            ext = ".png"
        }
        randomString := generateRandomString(8)  
        path := "banners/" + randomString + email + ext

        bannerURL, err = utils.UploadFileToSupabase(bannerFile, "banners", path)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload banner"})
            return
        }
    }

	req := &pb.EditProfileRequest{
        UserId:            userId,
		Name:              name,
		Username:          username,
		Email:             email,
		OldPassword:       oldPassword,
        NewPassword:       newPassword,
		Gender:            gender,
		DateOfBirth:       dateOfBirth,
		ProfilePicture:    profilePicURL,
		Banner:            bannerURL,
		SecurityQuestion:  securityQuestion,
		SecurityAnswer:    securityAnswer,
        Bio:               bio,
	}

    res, _ := client.UserClient.EditProfile(context.Background(), req)
    if res.Success == false {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// VerifyEmail godoc
// @Summary Verify user's email address
// @Description Verify the email using the provided verification code
// @Tags users
// @Accept json
// @Produce json
// @Param verify body proto.VerifyEmailRequest true "Email verification details"
// @Success 200 {object} proto.VerifyEmailResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Router /verify-email [post]
func (h *UserHandler) VerifyEmail(c *gin.Context) {
    var req pb.VerifyEmailRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    res, _ := client.UserClient.VerifyEmail(context.Background(), &req)
    if res.Success == false {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// GetQuestion godoc
// @Summary Get the security question for password reset
// @Description Retrieve the user's security question by email
// @Tags users
// @Accept json
// @Produce json
// @Param email path string true "User email"
// @Success 200 {object} proto.GetQuestionResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Router /security-question/{email} [get]
func (h *UserHandler) GetQuestion(c *gin.Context) {
    // var req pb.GetQuestionRequest
    
    // if err := c.ShouldBindJSON(&req); err != nil {
    //     c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
    //     return
    // }

    email := c.Param("email")

    if email == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Email is required"})
        return
    }

    // Prepare the request object with the email
    req := &pb.GetQuestionRequest{
        Email: email,
    }

    res, _ := client.UserClient.GetQuestion(context.Background(), req)
    if res.Success == false {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// ResetPassword godoc
// @Summary Reset user password
// @Description Reset the user's password by verifying the security answer
// @Tags users
// @Accept json
// @Produce json
// @Param reset body proto.ResetPasswordRequest true "Reset password details"
// @Success 200 {object} proto.ResetPasswordResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} swag_model.ErrorResponse
// @Router /reset-password [post]
func (h *UserHandler) ResetPassword(c *gin.Context) {
    var req pb.ResetPasswordRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    res, _ := client.UserClient.ResetPassword(context.Background(), &req)
    if res.Success == false {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// CheckUserByEmail godoc
// @Summary Check user's email in the database
// @Description Checking the user by email
// @Tags users
// @Accept json
// @Produce json
// @Param email path string true "User email"
// @Success 200 {object} proto.GetQuestionResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Router /check-user/{email} [get]
func (h *UserHandler) CheckUserByEmail(c *gin.Context) {
    email := c.Param("email")

    if email == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Email is required"})
        return
    }

    req := &pb.GetUserByEmailRequest{
        Email: email,
    }

    res, _ := client.UserClient.CheckUserByEmail(context.Background(), req)
    if res.Success == false {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// GetUserById godoc
// @Summary Get user data in the database
// @Description Getting user by id
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User Id"
// @Success 200 {object} proto.GetQuestionResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Router /get-user/{id} [get]
func (h *UserHandler) GetUserById(c *gin.Context) {
    userId := c.Param("userid")

    if userId == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User Id is required"})
        return
    }

    req := &pb.GetUserByIdRequest{
        Id: userId,
    }

    res, err := client.UserClient.GetUserById(context.Background(), req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
    }

    if res.Success == false {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

func (h *UserHandler) GetAllUser(c *gin.Context) {
    req := &pb.GetAllUserRequest{}

    res, err := client.UserClient.GetAllUser(context.Background(), req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
    }

    if res.Success == false {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// GetUserByUsername godoc
// @Summary Get user data by username
// @Description Get user by username
// @Tags users
// @Accept json
// @Produce json
// @Param username path string true "Username"
// @Success 200 {object} proto.GetUserByUsernameResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Router /get-user-by-username/{username} [get]
func (h *UserHandler) GetUserByUsername(c *gin.Context) {
    username := c.Param("username")

    if username == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Username is required"})
        return
    }

    req := &pb.GetUserByUsernameRequest{
        Username: username,
    }

    res, _ := client.UserClient.GetUserByUsername(context.Background(), req)
    if res.Success == false {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// GetFriends godoc
// @Summary Get user's friends
// @Description Get a list of friends for a specific user
// @Tags users
// @Accept json
// @Produce json
// @Param userid path string true "User ID"
// @Success 200 {object} proto.GetFriendsResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Router /get-friends/{userid} [get]
func (h *UserHandler) GetFriends(c *gin.Context) {
    userId := c.Param("userid")

    if userId == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User Id is required"})
        return
    }

    req := &pb.GetFriendsRequest{
        UserId: userId,
    }

    res, _ := client.UserClient.GetFriends(context.Background(), req)
    if res.Success == false {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// ResendCode godoc
// @Summary Resend code to user's email
// @Description Resend verification code to the user's email
// @Tags users
// @Accept json
// @Produce json
// @Param reset body proto.ResendCodeRequest true "Resent Code Request details"
// @Success 200 {object} proto.ResendCodeResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} swag_model.ErrorResponse
// @Router /resend-code [post]
func (h *UserHandler) ResendCode(c *gin.Context) {
    var req pb.ResendCodeRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    res, _ := client.UserClient.ResendCode(context.Background(), &req)
    if res.Success == false {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// DecodeJWT godoc
// @Summary Decode JWT token
// @Description Decodes a JWT token and returns the user information
// @Tags users
// @Accept json
// @Produce json
// @Param token body proto.DecodeJWTRequest true "JWT token to decode"
// @Success 200 {object} proto.DecodeJWTResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Router /decode-jwt [post]
func (h *UserHandler) DecodeJWT(c *gin.Context) {
    var req pb.DecodeJWTRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    res, _ := client.UserClient.DecodeJWT(context.Background(), &req)
    if res.Success == false {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// RefreshJWT godoc
// @Summary Refresh JWT token
// @Description Refresh an expired JWT token using a refresh token
// @Tags users
// @Accept json
// @Produce json
// @Param refresh body proto.RefreshJWTRequest true "Refresh JWT details"
// @Success 200 {object} proto.RefreshJWTResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} swag_model.ErrorResponse
// @Router /refresh-jwt [post]
func (h *UserHandler) RefreshJWT(c *gin.Context) {
    var req pb.RefreshJWTRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    res, _ := client.UserClient.RefreshJWT(context.Background(), &req)
    if res.Success == false {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

func (h *UserHandler) BanUser(c *gin.Context) {
    userID := c.Param("userid")
    fmt.Println("User ID:", userID)
    if userID == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
        return
    }

    req := &pb.BanRequest{
        Id: userID,
    }

    res, err := client.UserClient.Ban(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}


func (h *UserHandler) UnbanUser(c *gin.Context) {
    userID := c.Param("userid")
    if userID == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
        return
    }

    req := &pb.UnbanRequest{
        Id: userID,
    }

    res, err := client.UserClient.Unban(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// Deactivate godoc
// @Summary Deactivate user account
// @Description Deactivate the user's account based on user ID
// @Tags users
// @Accept json
// @Produce json
// @Param userid path string true "User ID"
// @Success 200 {object} proto.DeactivateResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Router /deactivate/{userid} [post]
func (h *UserHandler) Deactivate(c *gin.Context) {
    userID := c.Param("userid")
    if userID == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
        return
    }

    req := &pb.DeactivateRequest{
        UserId: userID,
    }

    res, err := client.UserClient.Deactivate(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// SetPrivate godoc
// @Summary Set user profile as private
// @Description Set the user's profile to private or public
// @Tags users
// @Accept json
// @Produce json
// @Param userid path string true "User ID"
// @Param private path string true "Private status"
// @Success 200 {object} proto.SetPrivateResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Router /set-private/{userid}/{private} [post]
func (h *UserHandler) SetPrivate(c *gin.Context) {
    userID := c.Param("userid")
    if userID == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
        return
    }

    privateStr := c.Param("private")
    if privateStr == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Private status is required"})
        return
    }

    private := false
    if privateStr == "true" {
        private = true
    }

    req := &pb.SetPrivateRequest{
        UserId: userID,
        Private: private,
    }

    res, err := client.UserClient.SetPrivate(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// Follow godoc
// @Summary Follow a user
// @Description Allows a user to follow another user
// @Tags users
// @Accept json
// @Produce json
// @Param follow body proto.FollowRequest true "Follow request details"
// @Success 200 {object} proto.FollowResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Router /follow [post]
func (h *UserHandler) Follow(c *gin.Context) {
    var req pb.FollowRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    res, err := client.UserClient.Follow(context.Background(), &req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// Unfollow godoc
// @Summary Unfollow a user
// @Description Allows a user to unfollow another user
// @Tags users
// @Accept json
// @Produce json
// @Param followerid path string true "Follower ID"
// @Param followedid path string true "Followed ID"
// @Success 200 {object} proto.UnfollowResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Router /unfollow/{followerid}/{followedid} [post]
func (h *UserHandler) Unfollow(c *gin.Context) {
    followerId := c.Param("followerid")
    if followerId == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "FFollower ID is required"})
        return
    }

    followedId := c.Param("followedid")
    if followedId == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Followed ID is required"})
        return
    }

    req := &pb.UnfollowRequest{
        FollowerId: followerId,
        FollowedId: followedId,
    }

    res, err := client.UserClient.Unfollow(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// CountFollower godoc
// @Summary Count number of followers
// @Description Get the number of followers for a user
// @Tags users
// @Accept json
// @Produce json
// @Param userid path string true "User ID"
// @Success 200 {object} proto.CountFollowersResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Router /count-follower/{userid} [get]
func (h *UserHandler) CountFollower(c *gin.Context) {
    userId := c.Param("userid")
    if userId == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
        return
    }

    req := &pb.CountFollowersRequest{
        UserId: userId,
    }

    res, err := client.UserClient.CountFollowers(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// CountFollowing godoc
// @Summary Count number of following
// @Description Get the number of following for a user
// @Tags users
// @Accept json
// @Produce json
// @Param userid path string true "User ID"
// @Success 200 {object} proto.CountFollowingResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Router /count-following/{userid} [get]
func (h *UserHandler) CountFollowing(c *gin.Context) {
    userId := c.Param("userid")
    if userId == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
        return
    }

    req := &pb.CountFollowingRequest{
        UserId: userId,
    }

    res, err := client.UserClient.CountFollowing(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// CheckFollow godoc
// @Summary Check if a user follows another user
// @Description Check if a user follows a specific user
// @Tags users
// @Accept json
// @Produce json
// @Param followerid path string true "Follower ID"
// @Param followedid path string true "Followed ID"
// @Success 200 {object} proto.CheckFollowResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Router /check-follow/{followerid}/{followedid} [get]
func (h *UserHandler) CheckFollow(c *gin.Context) {
    followerId := c.Param("followerid")
    if followerId == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "FFollower ID is required"})
        return
    }

    followedId := c.Param("followedid")
    if followedId == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Followed ID is required"})
        return
    }

    req := &pb.CheckFollowRequest{
        FollowerId: followerId,
        FollowedId: followedId,
    }

    res, _ := client.UserClient.CheckFollow(context.Background(), req)
    if !res.Success {
        fmt.Printf("Masuk kesini")
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// CheckFollower godoc
// @Summary Check if a user is a follower
// @Description Check if a user follows a specific user
// @Tags users
// @Accept json
// @Produce json
// @Param userid path string true "User ID"
// @Param followerid path string true "Follower ID"
// @Success 200 {object} proto.CheckFollowerResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Router /check-follower/{userid}/{followerid} [get]
func (h *UserHandler) CheckFollower(c *gin.Context) {
    userId := c.Param("userid")
    if userId == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
        return
    }

    followerId := c.Param("followerid")
    if followerId == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Follower ID is required"})
        return
    }

    req := &pb.CheckFollowerRequest{
        UserId: userId,
        FollowerId: followerId,
    }

    res, _ := client.UserClient.CheckFollower(context.Background(), req)
    if !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// Block godoc
// @Summary Block a user
// @Description Block another user from interacting with you
// @Tags users
// @Accept json
// @Produce json
// @Param block body proto.BlockRequest true "Block request details"
// @Success 200 {object} proto.BlockResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Router /block [post]
func (h *UserHandler) Block(c *gin.Context) {
    var req pb.BlockRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    res, err := client.UserClient.Block(context.Background(), &req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// Unblock godoc
// @Summary Unblock a user
// @Description Unblock a user that you previously blocked
// @Tags users
// @Accept json
// @Produce json
// @Param userid path string true "User ID"
// @Param blockedid path string true "Blocked ID"
// @Success 200 {object} proto.UnblockResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Router /unblock/{userid}/{blockedid} [post]
func (h *UserHandler) Unblock(c *gin.Context) {
    userId := c.Param("userid")
    if userId == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
        return
    }

    blockedId := c.Param("blockedid")
    if blockedId == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Blocked ID is required"})
        return
    }

    req := &pb.UnblockRequest{
        UserId:    userId,
        BlockedId: blockedId,
    }

    res, err := client.UserClient.Unblock(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// GetBlock godoc
// @Summary Get blocked users list
// @Description Retrieve a list of users that have been blocked
// @Tags users
// @Accept json
// @Produce json
// @Param userid path string true "User ID"
// @Success 200 {object} proto.GetBlockResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Router /get-block/{userid} [get]
func (h *UserHandler) GetBlock(c *gin.Context) {
    userId := c.Param("userid")
    if userId == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
        return
    }

    req := &pb.GetBlockRequest{
        UserId: userId,
    }

    res, err := client.UserClient.GetBlock(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// CheckBlock godoc
// @Summary Check if a user is blocked
// @Description Check if a specific user has blocked another user
// @Tags users
// @Accept json
// @Produce json
// @Param userid path string true "User ID"
// @Param blockedid path string true "Blocked ID"
// @Success 200 {object} proto.CheckBlockResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Router /check-block/{userid}/{blockedid} [get]
func (h *UserHandler) CheckBlock(c *gin.Context) {
    userId := c.Param("userid")
    if userId == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
        return
    }

    blockedId := c.Param("blockedid")
    if blockedId == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Blocked ID is required"})
        return
    }

    req := &pb.CheckBlockRequest{
        BlockerId: userId,
        BlockedId: blockedId,
    }

    res, err := client.UserClient.CheckBlock(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

func (h *UserHandler) SendNewsLetter(c *gin.Context) {
    var req pb.NewsLetterRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    res, err := client.UserClient.NewsLetter(context.Background(), &req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

func (h *UserHandler) VerifyUser(c *gin.Context){
    userId := c.Param("userid")
    
    if userId == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
    }

    var req pb.VerifyUserRequest
    req.Id = userId

    res, err := client.UserClient.VerifyUser(context.Background(), &req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}