// @title AY.com API
// @version 1.0
// @description This is a sample server for user service
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /

package main

import (
	"fmt"
	"log"
	"os"

	_ "github.com/Acad600-TPA/WEB-DO-242/backend/api-gateway/docs"
	"github.com/Acad600-TPA/WEB-DO-242/backend/api-gateway/internal/handler"
	"github.com/Acad600-TPA/WEB-DO-242/backend/api-gateway/utils"
	"github.com/dpapathanasiou/go-recaptcha"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

var oauth2Config oauth2.Config
var oauth2StateString = "randomstate"

func init() {
	clientID := os.Getenv("GOOGLE_CLIENT_ID")
	clientSecret := os.Getenv("GOOGLE_CLIENT_SECRET")
	redirectURL := os.Getenv("GOOGLE_REDIRECT_URL")

	if clientID == "" || clientSecret == "" || redirectURL == "" {
		fmt.Println("Missing environment variables for Google OAuth credentials")
	}

	oauth2Config = oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Scopes:       []string{"openid", "profile", "email"},
		Endpoint:     google.Endpoint,
	}
}

func main() {
    _ = godotenv.Load()

    r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "PATCH"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true, 
	}))

	recaptcha.Init("6LcxYCcrAAAAAFtCCCSLEfTEcuGBv7f891oOjnZd")
	utils.InitSupabaseStorage()
	userHandler := handler.NewUserHandler()
	threadHandler := handler.NewThreadHandler()
	messageHandler := handler.NewMessageHandler()
	notificationHandler := handler.NewNotificationHandler()
	communityHandler := handler.NewCommunityHandler()
	adminHandler := handler.NewAdminHandler()
	flaskHandler := handler.NewFlaskHandler()

	//Admin Service
	r.POST("/create-premium-request", adminHandler.CreatePremiumRequest)
	r.GET("/get-premium-request", adminHandler.GetPremiumRequest)
	r.PATCH("/update-premium-request", adminHandler.UpdatePremiumRequest)	

	r.POST("/create-report-request", adminHandler.CreateReportRequest)
	r.GET("/get-report-request", adminHandler.GetReportRequest)
	r.PATCH("/update-report-request", adminHandler.UpdateReportRequest)

	//Community Service
	r.POST("/create-community", communityHandler.CreateCommunity)
	r.GET("/get-all-communities", communityHandler.GetAllCommunity)
	r.GET("/get-community/:communityid", communityHandler.GetCommunity)
	r.GET("/get-user-communities/:userid", communityHandler.GetUserCommunity)

	r.POST("/add-community-participant", communityHandler.AddCommunityParticipant)
	r.DELETE("/remove-community-participant/:communityid/:userid", communityHandler.RemoveCommunityParticipant)
	r.GET("/get-community-participant/:communityid/:userid", communityHandler.GetCommunityParticipant)
	r.GET("/get-all-community-participants/:communityid", communityHandler.GetAllCommunityParticipant)

	r.PATCH("/set-role", communityHandler.SetRole)

	r.GET("/count-all-participants/:communityid", communityHandler.CountAllParticipant)
	r.GET("/count-participants-by-role/:communityid/:role", communityHandler.CountParticipantByRole)

	r.POST("/create-community-category", communityHandler.CreateCategory)
	r.DELETE("/delete-community-category/:category", communityHandler.DeleteCategory)
	r.PATCH("/update-community-category", communityHandler.UpdateCategory)
	r.GET("/get-community-categories", communityHandler.GetAllCategory)

	r.PATCH("/approve-community/:communityid", communityHandler.ApproveCommunity)
	r.PATCH("/reject-community/:communityid", communityHandler.RejectCommunity)

	//Notification Service
	r.POST("/send-notification", notificationHandler.SendNotification)
	r.POST("/create-notification-setting", notificationHandler.CreateNotificationSetting)

	r.DELETE("/delete-notification/:notificationid", notificationHandler.DeleteNotification)

	r.PATCH("/update-notification-setting", notificationHandler.UpdateNotificationSetting)

	r.GET("/get-notification/:userid", notificationHandler.GetNotification)
	r.GET("/get-notification-setting/:userid", notificationHandler.GetNotificationSetting)

	//Message Service
    r.POST("/create-chat", messageHandler.CreateChat)
    r.POST("/add-participant", messageHandler.AddParticipant)
    r.POST("/send-message", messageHandler.SendMessage)

    r.PATCH("/unsend-message/:messageid", messageHandler.UnsendMessage)

    r.GET("/get-chat/:userid", messageHandler.GetChatsByUserID)
    r.GET("/get-participant/:chatid", messageHandler.GetParticipantsByChatID)
    r.GET("/get-message/:chatid", messageHandler.GetMessagesByChatID)

	r.DELETE("/remove-participant/:chatid/:userid", messageHandler.RemoveParticipant)
    
	//User Service
    r.GET("/get-question/:email", userHandler.GetQuestion)
    r.GET("/check-user/:email", userHandler.CheckUserByEmail)
    r.GET("/get-user/:userid", userHandler.GetUserById)
    r.GET("/get-friends/:userid", userHandler.GetFriends)
    r.GET("/get-user-username/:username", userHandler.GetUserByUsername)
	r.GET("/check-follower/:userid/:followerid", userHandler.CheckFollower)
	r.GET("/get-all-user", userHandler.GetAllUser)
	
    r.POST("/register", userHandler.Register)
    r.POST("/login", userHandler.Login)
    r.POST("/verify", userHandler.VerifyEmail)
    r.POST("/reset-password", userHandler.ResetPassword)
    r.POST("/resend-code", userHandler.ResendCode)
    r.POST("/decode-jwt", userHandler.DecodeJWT)
    r.POST("/refresh-jwt", userHandler.RefreshJWT)
	r.POST("/newsletter", userHandler.SendNewsLetter)

	r.PATCH("/deactivate/:userid", userHandler.Deactivate)
	r.PATCH("/set-private/:userid/:private", userHandler.SetPrivate)
	r.PATCH("/edit-profile", userHandler.EditProfile)
	r.PATCH("/ban-user/:userid", userHandler.BanUser)
	r.PATCH("/unban-user/:userid", userHandler.UnbanUser)
	r.PATCH("/verify-user/:userid", userHandler.VerifyUser)

	//Follow
    r.POST("/follow", userHandler.Follow)
    r.DELETE("/unfollow/:followerid/:followedid", userHandler.Unfollow)
    r.GET("/count-follower/:userid", userHandler.CountFollower)
    r.GET("/count-following/:userid", userHandler.CountFollowing)
    r.GET("/check-follow/:followerid/:followedid", userHandler.CheckFollow)

	//Block
    r.POST("/block", userHandler.Block)
    r.DELETE("/unblock/:userid/:blockedid", userHandler.Unblock)
    r.GET("/get-block/:userid", userHandler.GetBlock)
    r.GET("/check-block/:userid/:blockedid", userHandler.CheckBlock)
	
	//Thread Service
	r.POST("/create-thread", threadHandler.CreateThread)
	r.GET("/get-thread", threadHandler.GetAllThread)
	r.GET("/get-specific-thread/:threadid", threadHandler.GetThreadById)
	r.GET("/get-thread-user/:userid", threadHandler.GetThreadUser)
	r.PATCH("/pin-thread/:threadid", threadHandler.PinThread)
	r.PATCH("/unpin-thread/:threadid", threadHandler.UnpinThread)
	r.DELETE("/delete-thread/:threadid", threadHandler.DeleteThread)

	r.POST("/create-thread-category", threadHandler.CreateCategory)
	r.DELETE("/delete-thread-category/:category", threadHandler.DeleteCategory)
	r.PATCH("/update-thread-category", threadHandler.UpdateCategory)
	r.GET("/get-thread-categories", threadHandler.GetAllCategory)

	//Bookmark
	r.POST("/create-bookmark", threadHandler.CreateBookmark)
	r.GET("/get-bookmarks/:userid", threadHandler.GetAllBookmark)
	r.GET("/get-bookmark/:userid/:threadid", threadHandler.GetBookmark)
	r.DELETE("/remove-bookmark/:userid/:threadid", threadHandler.RemoveBookmark)

	//Like
	r.POST("/create-like", threadHandler.CreateLike)
	r.GET("/get-likes/:userid", threadHandler.GetAllLike)
	r.GET("/get-like/:userid/:threadid", threadHandler.GetLike)
	r.GET("/get-like-count-thread/:threadid", threadHandler.GetLikeCountByThread)
	r.GET("/get-like-count-reply/:replyid", threadHandler.GetLikeCountByThread)
	r.DELETE("/remove-like-thread/:userid/:threadid", threadHandler.RemoveLikeByThread)
	r.DELETE("/remove-like-reply/:userid/:replyid", threadHandler.RemoveLikeByReply)

	//Repost
	r.POST("/create-repost", threadHandler.CreateRepost)
	r.GET("/get-reposts/:userid", threadHandler.GetAllRepost)
	r.GET("/get-repost/:userid/:threadid", threadHandler.GetRepost)
	r.GET("/get-repost-count/:threadid", threadHandler.GetRepostCount)
	r.DELETE("/remove-repost/:userid/:threadid", threadHandler.RemoveRepost)

	//Reply
	r.POST("/create-reply", threadHandler.CreateReply)
	r.GET("/get-reply-by-user/:userid", threadHandler.GetReplyByUser)
	r.GET("/get-reply-by-thread/:threadid", threadHandler.GetReplyByParent)
	r.GET("/get-reply-count/:threadid", threadHandler.GetReplyCount)
	r.GET("/get-user-reply/:userid", threadHandler.GetUserReply)

	//Vote
	r.POST("/vote", threadHandler.Vote)
	r.GET("/check-vote/:userid/:pollid", threadHandler.CheckVote)

	//FLASK
	r.POST("/face-detection", flaskHandler.FaceDetection)
	
	//Swagger
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	
	//Google Oauth 
	r.GET("/google", userHandler.Google)
	r.GET("/callback", userHandler.GoogleCallback)

	port := os.Getenv("API_GATEWAY_PORT")
	if port == "" {
		port = "8080"
	}
	
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to run API Gateway:", err)
	}
}
