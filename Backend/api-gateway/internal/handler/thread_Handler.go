package handler

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/Acad600-TPA/WEB-DO-242/backend/api-gateway/internal/client"
	pb "github.com/Acad600-TPA/WEB-DO-242/backend/api-gateway/proto"
	"github.com/Acad600-TPA/WEB-DO-242/backend/api-gateway/utils"
	"github.com/gin-gonic/gin"
)

type ThreadHandler struct{}

func NewThreadHandler() *ThreadHandler {
    client.InitThreadClient()
    return &ThreadHandler{}
}

func generateRandomString(n int) string {
    bytes := make([]byte, n)
    _, err := rand.Read(bytes)
    if err != nil {
        panic(err)
    }
    return hex.EncodeToString(bytes)
}

func cleanPollOptions(pollOptionsStr string) string {
    re := regexp.MustCompile(`[\[\]]`)
    cleanedString := re.ReplaceAllString(pollOptionsStr, "")

    return cleanedString
}

// CreateThread creates a new thread
// @Summary Create a new thread
// @Description Creates a new thread in the system
// @Tags threads
// @Accept json
// @Produce json
// @Param thread body proto.CreateThreadRequest true "Thread data"
// @Success 200 {object} proto.CreateThreadResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Router /create-thread [post]
func (h *ThreadHandler) CreateThread(c *gin.Context) {
    var mediaURL []string
    var err error
    var poll_options []string
    var poll_expire_at string
    var categories []string

    user_id := c.PostForm("user_id")
    content := c.PostForm("content")
    is_advertisement := c.PostForm("is_advertisement")
    reply_permission := c.PostForm("reply_permission")
    thread_type := c.PostForm("thread_type")
    scheduled_post_at := c.PostForm("scheduled_post_at")

    if thread_type == "poll" {
        pollOptionsStr := c.PostForm("poll_options")
        cleanedString := cleanPollOptions(pollOptionsStr)
        poll_options = strings.Split(cleanedString, ",") 
        poll_expire_at = c.PostForm("poll_expire_at")
    }

    community_id := c.PostForm("community_id")

	categoriesStr := c.PostForm("categories")
	cleanedString := cleanPollOptions(categoriesStr)
	categories = strings.Split(cleanedString, ",")

    mediaFiles, err := c.MultipartForm()
    if err != nil {
        log.Fatal(err);
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    files := mediaFiles.File["media_urls"]
    for _, file := range files {
        if file != nil {
            ext := filepath.Ext(file.Filename)
            fmt.Println("Files URLS", file.Filename, ext)
            if ext == "" {
                ext = ".png"
            }

            timestamp := time.Now().Format("20060102150405")
            randomString := generateRandomString(8)  
            path := fmt.Sprintf("thread_media/%s_%s%s", randomString, timestamp, ext)

            mediaURLStr, err := utils.UploadFileToSupabase(file, "thread-media", path)
            if err != nil {
                c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload media"})
                return
            }

            mediaURL = append(mediaURL, mediaURLStr)
        }
    }

    req := &pb.CreateThreadRequest{
        UserId: user_id,
        Content: content,
        MediaUrls: mediaURL,
        IsAdvertisement: is_advertisement == "true",
        ReplyPermission: reply_permission,
        ThreadType: thread_type,
        ScheduledPostAt: scheduled_post_at,
        PollOptions: poll_options,
        PollExpireAt: poll_expire_at,
        PostedInCommunityId: community_id,
        Categories: categories,
	}

    // var req pb.CreateThreadRequest
    // if err := c.ShouldBindJSON(&req); err != nil {
    //     c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
    //     return
    // }

    res, _ := client.ThreadClient.CreateThread(context.Background(), req)

    if !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// GetAllThread retrieves all threads
// @Summary Get all threads
// @Description Retrieve a list of all threads
// @Tags threads
// @Accept json
// @Produce json
// @Success 200 {object} proto.GetThreadResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Router /get-thread [get]
func (h *ThreadHandler) GetAllThread(c *gin.Context) {
    req := &pb.EmptyRequest{}

    res, _ := client.ThreadClient.GetAllThread(context.Background(), req)
    if !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// GetThreadById retrieves a specific thread by ID
// @Summary Get a specific thread by its ID
// @Description Retrieve a thread by its ID
// @Tags threads
// @Accept json
// @Produce json
// @Param threadid path string true "Thread ID"
// @Success 200 {object} proto.GetSpecificThreadResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.GetSpecificThreadResponse
// @Router /get-thread/{threadid} [get]
func (h *ThreadHandler) GetThreadById(c *gin.Context) {
    threadID := c.Param("threadid")
    if threadID == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Thread ID is required"})
        return
    }

    req := &pb.GetSpecificThreadRequest{
        ThreadId: threadID,
    }

    res, err := client.ThreadClient.GetThread(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// GetThreadUser retrieves all threads by a specific user
// @Summary Get all threads by a specific user
// @Description Retrieve all threads created by a specific user by providing the user ID
// @Tags threads
// @Accept json
// @Produce json
// @Param userid path string true "User ID"
// @Success 200 {object} proto.GetUserThreadResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.GetUserThreadResponse
// @Router /get-user-thread/{userid} [get]
func (h *ThreadHandler) GetThreadUser(c *gin.Context) {
    userID := c.Param("userid")
    if userID == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "user ID is required"})
        return
    }

    req := &pb.GetUserThreadRequest{
        UserId: userID,
    }

    res, err := client.ThreadClient.GetUserThread(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// DeleteThread deletes a thread by ID
// @Summary Delete a thread by its ID
// @Description Delete a specific thread by its ID
// @Tags threads
// @Accept json
// @Produce json
// @Param threadid path string true "Thread ID"
// @Success 200 {object} proto.DeleteThreadResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.DeleteThreadResponse
// @Router /delete-thread/{threadid} [delete]
func (h *ThreadHandler) DeleteThread(c *gin.Context) {
    threadID := c.Param("threadid")
    if threadID == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Thread ID is required"})
        return
    }

    req := &pb.DeleteThreadRequest{
        ThreadId: threadID,
    }

    res, err := client.ThreadClient.DeleteThread(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// PinThread pins a specific thread
// @Summary Pin a specific thread
// @Description Pin a thread to the top of the feed
// @Tags threads
// @Accept json
// @Produce json
// @Param threadid path string true "Thread ID"
// @Success 200 {object} proto.PinThreadResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.PinThreadResponse
// @Router /pin-thread/{threadid} [post]
func (h *ThreadHandler) PinThread(c *gin.Context) {
    threadID := c.Param("threadid")
    if threadID == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Thread ID is required"})
        return
    }

    req := &pb.PinThreadRequest{
        ThreadId: threadID,
    }

    res, err := client.ThreadClient.PinThread(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// UnpinThread unpins a specific thread
// @Summary Unpin a specific thread
// @Description Unpin a thread from the top of the feed
// @Tags threads
// @Accept json
// @Produce json
// @Param threadid path string true "Thread ID"
// @Success 200 {object} proto.UnpinThreadResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.UnpinThreadResponse
// @Router /unpin-thread/{threadid} [post]
func (h *ThreadHandler) UnpinThread(c *gin.Context) {
    threadID := c.Param("threadid")
    if threadID == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Thread ID is required"})
        return
    }

    req := &pb.UnpinThreadRequest{
        ThreadId: threadID,
    }

    res, err := client.ThreadClient.UnpinThread(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// CreateBookmark creates a bookmark for a thread
// @Summary Create a bookmark for a thread
// @Description Allows a user to create a bookmark for a specific thread
// @Tags threads
// @Accept json
// @Produce json
// @Param body body proto.SetBookmarkRequest true "Bookmark Request"
// @Success 200 {object} proto.SetBookmarkResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.SetBookmarkResponse
// @Router /create-bookmark [post]
func (h *ThreadHandler) CreateBookmark(c *gin.Context) {
    var req pb.SetBookmarkRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    res, err := client.ThreadClient.SetBookmark(context.Background(), &req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, gin.H{"error": res.Message})
        return
    }

    c.JSON(http.StatusOK, res)
}

// GetAllBookmark retrieves all bookmarks for a specific user
// @Summary Get all bookmarks for a specific user
// @Description Retrieve all bookmarks created by a user
// @Tags threads
// @Accept json
// @Produce json
// @Param userid path string true "User ID"
// @Success 200 {object} proto.GetAllBookmarkResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.GetAllBookmarkResponse
// @Router /get-all-bookmark/{userid} [get]
func (h *ThreadHandler) GetAllBookmark(c *gin.Context) {
    userID := c.Param("userid")
    if userID == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
        return
    }

    req := &pb.GetAllBookmarkRequest{
        UserId: userID,
    }

    res, err := client.ThreadClient.GetAllBookmark(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// GetBookmark retrieves a specific bookmark for a user and thread
// @Summary Get a specific bookmark for a user and thread
// @Description Retrieve a specific bookmark based on user ID and thread ID
// @Tags threads
// @Accept json
// @Produce json
// @Param userid path string true "User ID"
// @Param threadid path string true "Thread ID"
// @Success 200 {object} proto.GetBookmarkResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.GetBookmarkResponse
// @Router /get-bookmark/{userid}/{threadid} [get]
func (h *ThreadHandler) GetBookmark(c *gin.Context) {
    userID := c.Param("userid")
    threadID := c.Param("threadid")

    if userID == "" || threadID == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID and Thread ID are required"})
        return
    }

    req := &pb.GetBookmarkRequest{
        UserId:  userID,
        ThreadId: threadID,
    }

    res, err := client.ThreadClient.GetBookmark(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// RemoveBookmark removes a bookmark for a user and thread
// @Summary Remove a bookmark for a user and thread
// @Description Allows a user to remove a bookmark for a specific thread
// @Tags threads
// @Accept json
// @Produce json
// @Param userid path string true "User ID"
// @Param threadid path string true "Thread ID"
// @Success 200 {object} proto.RemoveBookmarkResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.RemoveBookmarkResponse
// @Router /remove-bookmark/{userid}/{threadid} [delete]
func (h *ThreadHandler) RemoveBookmark(c *gin.Context) {
    userID := c.Param("userid")
    threadID := c.Param("threadid")
    if userID == "" || threadID == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID & Thread ID is required"})
        return
    }

    req := &pb.RemoveBookmarkRequest{
        UserId: userID,
        ThreadId: threadID,
    }

    res, err := client.ThreadClient.RemoveBookmark(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, gin.H{"error": res.Message})
        return
    }

    c.JSON(http.StatusOK, res)
}

// CreateLike creates a like on a thread
// @Summary Create a like on a thread
// @Description Like a thread
// @Tags threads
// @Accept json
// @Produce json
// @Param body body proto.SetLikeRequest true "Like request"
// @Success 200 {object} proto.SetLikeResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.SetLikeResponse
// @Router /like [post]
func (h *ThreadHandler) CreateLike(c *gin.Context) {
    var req pb.SetLikeRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    res, err := client.ThreadClient.SetLike(context.Background(), &req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// GetLike retrieves a like for a specific user and thread
// @Summary Get like for a specific user and thread
// @Description Retrieve if a user has liked a specific thread by providing the user ID and thread ID
// @Tags threads
// @Accept json
// @Produce json
// @Param userid path string true "User ID"
// @Param threadid path string true "Thread ID"
// @Success 200 {object} proto.GetLikeResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.GetLikeResponse
// @Router /get-like/{userid}/{threadid} [get]
func (h *ThreadHandler) GetLike(c *gin.Context) {
    userID := c.Param("userid")
    threadID := c.Param("threadid")

    if userID == "" || threadID == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID and Thread ID are required"})
        return
    }

    req := &pb.GetLikeRequest{
        UserId:  userID,
        ThreadId: threadID,
    }

    res, err := client.ThreadClient.GetLike(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// GetAllLike retrieves all the likes for a specific user
// @Summary Get all likes for a specific user
// @Description Retrieve all threads liked by a specific user
// @Tags threads
// @Accept json
// @Produce json
// @Param userid path string true "User ID"
// @Success 200 {object} proto.GetAllLikeResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.GetAllLikeResponse
// @Router /get-all-like/{userid} [get]
func (h *ThreadHandler) GetAllLike(c *gin.Context) {
    userID := c.Param("userid")
    if userID == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
        return
    }

    req := &pb.GetAllLikeRequest{
        UserId: userID,
    }

    res, err := client.ThreadClient.GetAllLike(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, gin.H{"error": res.Message})
        return
    }

    c.JSON(http.StatusOK, res)
}

// GetLikeCountByThread retrieves the like count for a specific thread
// @Summary Get the like count for a thread
// @Description Retrieve the like count for a specific thread
// @Tags threads
// @Accept json
// @Produce json
// @Param threadid path string true "Thread ID"
// @Success 200 {object} proto.GetLikeByThreadResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.GetLikeByThreadResponse
// @Router /get-like-count/{threadid} [get]
func (h *ThreadHandler) GetLikeCountByThread(c *gin.Context) {
    threadID := c.Param("threadid")
    if threadID == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Thread ID is required"})
        return
    }

    req := &pb.GetLikeByThreadRequest{
        ThreadId: threadID,
    }

    res, err := client.ThreadClient.GetLikeByThread(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, gin.H{"error": res.Message})
        return
    }

    c.JSON(http.StatusOK, res)
}

// GetLikeCountByReply retrieves the like count for a specific reply
// @Summary Get like count for a specific reply
// @Description Retrieve the number of likes for a specific reply
// @Tags threads
// @Accept json
// @Produce json
// @Param replyid path string true "Reply ID"
// @Success 200 {object} proto.GetLikeByReplyResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.GetLikeByReplyResponse
// @Router /get-like-count-by-reply/{replyid} [get]
func (h *ThreadHandler) GetLikeCountByReply(c *gin.Context) {
    replyID := c.Param("replyid")
    if replyID == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Reply ID is required"})
        return
    }

    req := &pb.GetLikeByReplyRequest{
        ReplyId: replyID,
    }

    res, err := client.ThreadClient.GetLikeByReply(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// RemoveLikeByThread removes a like for a specific thread
// @Summary Remove like from a specific thread
// @Description Remove a like from a thread for a specific user
// @Tags threads
// @Accept json
// @Produce json
// @Param userid path string true "User ID"
// @Param threadid path string true "Thread ID"
// @Success 200 {object} proto.RemoveLikeByThreadResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.RemoveLikeByThreadResponse
// @Router /remove-like-by-thread/{userid}/{threadid} [delete]
func (h *ThreadHandler) RemoveLikeByThread(c *gin.Context) {
    userID := c.Param("userid")
    threadID := c.Param("threadid")
    if userID == "" || threadID == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID & Thread ID is required"})
        return
    }

    req := &pb.RemoveLikeByThreadRequest{
        UserId: userID,
        ThreadId: threadID,
    }

    res, err := client.ThreadClient.RemoveLikeByThread(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, gin.H{"error": res.Message})
        return
    }

    c.JSON(http.StatusOK, res)
}

// RemoveLikeByReply removes a like for a specific reply
// @Summary Remove like from a specific reply
// @Description Remove a like from a reply for a specific user
// @Tags threads
// @Accept json
// @Produce json
// @Param userid path string true "User ID"
// @Param replyid path string true "Reply ID"
// @Success 200 {object} proto.RemoveLikeByReplyResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.RemoveLikeByReplyResponse
// @Router /remove-like-by-reply/{userid}/{replyid} [delete]
func (h *ThreadHandler) RemoveLikeByReply(c *gin.Context) {
    userID := c.Param("userid")
    replyID := c.Param("replyid")
    if userID == "" || replyID == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID & Reply ID is required"})
        return
    }

    req := &pb.RemoveLikeByReplyRequest{
        UserId: userID,
        ReplyId: replyID,
    }

    res, err := client.ThreadClient.RemoveLikeByReply(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, gin.H{"error": res.Message})
        return
    }

    c.JSON(http.StatusOK, res)
}

// CreateRepost creates a repost for a thread
// @Summary Create a repost for a thread
// @Description Allows a user to repost a thread
// @Tags threads
// @Accept json
// @Produce json
// @Param body body proto.SetRepostRequest true "Repost Request"
// @Success 200 {object} proto.SetRepostResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.SetRepostResponse
// @Router /create-repost [post]
func (h *ThreadHandler) CreateRepost(c *gin.Context) {
    var req pb.SetRepostRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    res, err := client.ThreadClient.SetRepost(context.Background(), &req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// GetAllRepost retrieves all reposted threads by a user
// @Summary Get all reposted threads by a user
// @Description Retrieve all threads reposted by a specific user
// @Tags threads
// @Accept json
// @Produce json
// @Param userid path string true "User ID"
// @Success 200 {object} proto.GetAllRepostResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.GetAllRepostResponse
// @Router /get-all-repost/{userid} [get]
func (h *ThreadHandler) GetAllRepost(c *gin.Context) {
    userID := c.Param("userid")
    if userID == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
        return
    }

    req := &pb.GetAllRepostRequest{
        UserId: userID,
    }

    res, err := client.ThreadClient.GetAllRepost(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// GetRepost retrieves a repost for a specific user and thread
// @Summary Get repost for a specific user and thread
// @Description Retrieve whether a specific user has reposted a thread
// @Tags threads
// @Accept json
// @Produce json
// @Param userid path string true "User ID"
// @Param threadid path string true "Thread ID"
// @Success 200 {object} proto.GetRepostResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.GetRepostResponse
// @Router /get-repost/{userid}/{threadid} [get]
func (h *ThreadHandler) GetRepost(c *gin.Context) {
    userID := c.Param("userid")
    threadID := c.Param("threadid")

    if userID == "" || threadID == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID and Thread ID are required"})
        return
    }

    req := &pb.GetRepostRequest{
        UserId:  userID,
        ThreadId: threadID,
    }

    res, err := client.ThreadClient.GetRepost(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// GetRepostCount retrieves the repost count for a thread
// @Summary Get repost count for a thread
// @Description Retrieve the number of reposts for a specific thread
// @Tags threads
// @Accept json
// @Produce json
// @Param threadid path string true "Thread ID"
// @Success 200 {object} proto.GetRepostCountResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.GetRepostCountResponse
// @Router /get-repost-count/{threadid} [get]
func (h *ThreadHandler) GetRepostCount(c *gin.Context) {
    threadID := c.Param("threadid")

    if threadID == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID and Thread ID are required"})
        return
    }

    req := &pb.GetRepostCountRequest{
        ThreadId: threadID,
    }

    res, err := client.ThreadClient.GetRepostCount(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// RemoveRepost removes a repost for a specific user and thread
// @Summary Remove repost for a specific user and thread
// @Description Allows a user to remove a repost for a specific thread
// @Tags threads
// @Accept json
// @Produce json
// @Param userid path string true "User ID"
// @Param threadid path string true "Thread ID"
// @Success 200 {object} proto.RemoveRepostResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.RemoveRepostResponse
// @Router /remove-repost/{userid}/{threadid} [delete]
func (h *ThreadHandler) RemoveRepost(c *gin.Context) {
    userID := c.Param("userid")
    threadID := c.Param("threadid")
    if userID == "" || threadID == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID & Thread ID is required"})
        return
    }

    req := &pb.RemoveRepostRequest{
        UserId: userID,
        ThreadId: threadID,
    }

    res, err := client.ThreadClient.RemoveRepost(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, gin.H{"error": res.Message})
        return
    }

    c.JSON(http.StatusOK, res)
}

// CreateReply creates a new reply to a thread
// @Summary Create a new reply to a thread
// @Description Allows a user to reply to a thread, possibly with media and poll options
// @Tags threads
// @Accept json
// @Produce json
// @Param body body proto.CreateReplyRequest true "Reply request data"
// @Success 200 {object} proto.CreateReplyResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.CreateReplyResponse
// @Router /create-reply [post]
func (h *ThreadHandler) CreateReply(c *gin.Context) {
    // var req pb.CreateReplyRequest
    // if err := c.ShouldBindJSON(&req); err != nil {
    //     c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
    //     return
    // }

    var mediaURL []string
    var poll_options []string
    var poll_expire_at string

    user_id := c.PostForm("user_id")
    content := c.PostForm("content")
    parent_id := c.PostForm("parent_id")

    thread_type := c.PostForm("thread_type")
    scheduled_post_at := c.PostForm("scheduled_post_at")

    if thread_type == "poll" {
        pollOptionsStr := c.PostForm("poll_options")
        cleanedString := cleanPollOptions(pollOptionsStr)
        poll_options = strings.Split(cleanedString, ",") 
        poll_expire_at = c.PostForm("poll_expire_at")
    }

    mediaFiles, err := c.MultipartForm()
    if err != nil {
        log.Fatal(err);
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    files := mediaFiles.File["media_urls"]
    for _, file := range files {
        if file != nil {
            ext := filepath.Ext(file.Filename)
            if ext == "" {
                ext = ".png"
            }

            timestamp := time.Now().Format("20060102150405")
            randomString := generateRandomString(8)  
            path := fmt.Sprintf("thread_media/%s_%s%s", randomString, timestamp, ext)

            mediaURLStr, err := utils.UploadFileToSupabase(file, "thread-media", path)
            if err != nil {
                c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload media"})
                return
            }

            mediaURL = append(mediaURL, mediaURLStr)
        }
    }

    req := &pb.CreateReplyRequest{
        UserId: user_id,
        Content: content,
        MediaUrls: mediaURL,
        ParentId: parent_id,
        ScheduledPostAt: scheduled_post_at,
        ThreadType: thread_type,
        PollOptions: poll_options,
        PollExpireAt: poll_expire_at,
    }

    res, err := client.ThreadClient.CreateReply(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// GetReplyByUser retrieves all replies by a specific user
// @Summary Get all replies by a specific user
// @Description Retrieve all the replies made by a specific user
// @Tags threads
// @Accept json
// @Produce json
// @Param userid path string true "User ID"
// @Success 200 {object} proto.GetReplyByUserResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.GetReplyByUserResponse
// @Router /get-reply-by-user/{userid} [get]
func (h *ThreadHandler) GetReplyByUser(c *gin.Context) {
    userID := c.Param("userid")
    if userID == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
        return
    }

    req := &pb.GetReplyByUserRequest{
        UserId: userID,
    }

    res, err := client.ThreadClient.GetReplyByUser(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// GetUserReply retrieves all replies by a specific user
// @Summary Get all replies by a specific user
// @Description Retrieve all replies made by a user
// @Tags threads
// @Accept json
// @Produce json
// @Param userid path string true "User ID"
// @Success 200 {object} proto.GetUserReplyResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.GetUserReplyResponse
// @Router /get-user-reply/{userid} [get]
func (h *ThreadHandler) GetUserReply(c *gin.Context) {
    userID := c.Param("userid")
    if userID == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
        return
    }

    req := &pb.GetUserReplyRequest{
        UserId: userID,
    }

    res, err := client.ThreadClient.GetUserReply(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// GetReplyByParent retrieves all replies under a specific parent (thread)
// @Summary Get replies by parent thread ID
// @Description Retrieve all replies to a specific thread
// @Tags threads
// @Accept json
// @Produce json
// @Param threadid path string true "Thread ID"
// @Success 200 {object} proto.GetReplyByParentResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.GetReplyByParentResponse
// @Router /get-reply-by-parent/{threadid} [get]
func (h *ThreadHandler) GetReplyByParent(c *gin.Context) {
    threadID := c.Param("threadid")
    if threadID == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Thread ID is required"})
        return
    }

    req := &pb.GetReplyByParentRequest{
        ParentId: threadID,
    }

    res, err := client.ThreadClient.GetReplyByParent(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// GetReplyCount retrieves the number of replies for a specific thread
// @Summary Get reply count for a specific thread
// @Description Retrieve the number of replies for a thread
// @Tags threads
// @Accept json
// @Produce json
// @Param threadid path string true "Thread ID"
// @Success 200 {object} proto.GetReplyCountByThreadResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.GetReplyCountByThreadResponse
// @Router /get-reply-count/{threadid} [get]
func (h *ThreadHandler) GetReplyCount(c *gin.Context) {
    threadID := c.Param("threadid")

    if threadID == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID and Thread ID are required"})
        return
    }

    req := &pb.GetReplyCountByThreadRequest{
        ThreadId: threadID,
    }

    res, err := client.ThreadClient.GetReplyCountByThread(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// Vote allows a user to vote on a poll in a thread
// @Summary Vote on a poll in a thread
// @Description Allows a user to vote on a poll option within a thread
// @Tags threads
// @Accept json
// @Produce json
// @Param body body proto.VoteRequest true "Vote request data"
// @Success 200 {object} proto.VoteResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.VoteResponse
// @Router /vote [post]
func (h *ThreadHandler) Vote(c *gin.Context) {
    var req pb.VoteRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    res, err := client.ThreadClient.Vote(context.Background(), &req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// CheckVote checks if a user has already voted on a specific poll
// @Summary Check if a user has voted on a poll
// @Description Allows a user to check if they have voted on a specific poll
// @Tags threads
// @Accept json
// @Produce json
// @Param userid path string true "User ID"
// @Param pollid path string true "Poll ID"
// @Success 200 {object} proto.CheckVoteResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.CheckVoteResponse
// @Router /check-vote/{userid}/{pollid} [get]
func (h *ThreadHandler) CheckVote(c *gin.Context) {
    userID := c.Param("userid")
    if userID == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
        return
    }

    pollID := c.Param("pollid")
    if pollID == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Poll ID is required"})
        return
    }

    req := &pb.CheckVoteRequest{
        UserId: userID,
        PollId: pollID,
    }

    res, err := client.ThreadClient.CheckVote(context.Background(), req)
    if err != nil || !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}


func (h *ThreadHandler) CreateCategory(c *gin.Context) {
	var req pb.CreateThreadCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, _ := client.ThreadClient.CreateThreadCategory(context.Background(), &req)
	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *ThreadHandler) UpdateCategory(c *gin.Context) {
	var req pb.UpdateThreadCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, _ := client.ThreadClient.UpdateThreadCategory(context.Background(), &req)
	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *ThreadHandler) GetAllCategory(c *gin.Context) {
	var req pb.EmptyRequest

	res, _ := client.ThreadClient.GetThreadCategories(context.Background(), &req)
	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *ThreadHandler) DeleteCategory(c *gin.Context) {
	category := c.Param("category")
	req := &pb.DeleteThreadCategoryRequest{Category: category}

	res, _ := client.ThreadClient.DeleteThreadCategory(context.Background(), req)
	if !res.Success {
		c.JSON(http.StatusInternalServerError, res)
		return
	}

	c.JSON(http.StatusOK, res)
}