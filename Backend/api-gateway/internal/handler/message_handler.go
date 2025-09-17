package handler

import (
	"context"
	"fmt"
	"net/http"
	"path/filepath"

	"github.com/Acad600-TPA/WEB-DO-242/backend/api-gateway/internal/client"
	pb "github.com/Acad600-TPA/WEB-DO-242/backend/api-gateway/proto"
	"github.com/Acad600-TPA/WEB-DO-242/backend/api-gateway/utils"
	"github.com/gin-gonic/gin"
)

type MessageHandler struct{}

func NewMessageHandler() *MessageHandler {
    client.InitMessageClient()
    return &MessageHandler{}
}

// CreateChat creates a new chat (either group or private)
// @Summary Create a new chat
// @Description Create a new chat (group or private) by providing user IDs
// @Accept json
// @Produce json
// @Param body body proto.CreateChatRequest true "Request Body for Creating Chat"
// @Success 200 {object} proto.CreateChatResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.CreateChatResponse
// @Router /chats [post]
func (h *MessageHandler) CreateChat(c *gin.Context) {
    var req pb.CreateChatRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    res, _ := client.MessageClient.CreateChat(context.Background(), &req)
    fmt.Println(res)
    if !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// AddParticipant adds a participant to a chat
// @Summary Add a participant to a chat
// @Description Add a user to an existing chat by providing the chat ID and user ID
// @Accept json
// @Produce json
// @Param body body proto.AddParticipantRequest true "Request Body for Adding Participant"
// @Success 200 {object} proto.AddParticipantResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.AddParticipantResponse
// @Router /chats/participants [post]
func (h *MessageHandler) AddParticipant(c *gin.Context) {
    var req pb.AddParticipantRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    res, _ := client.MessageClient.AddParticipant(context.Background(), &req)
    if !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// SendMessage sends a message to a chat, possibly with media
// @Summary Send a message to a chat
// @Description Send a text or media message to a chat
// @Accept multipart/form-data
// @Produce json
// @Param chat_id formData string true "Chat ID"
// @Param sender_id formData string true "Sender ID"
// @Param text formData string true "Message Text"
// @Param media formData file false "Media File"
// @Success 200 {object} proto.SendMessageResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.SendMessageResponse
// @Router /chats/messages [post]
func (h *MessageHandler) SendMessage(c *gin.Context) {
    // var req pb.SendMessageRequest
    // if err := c.ShouldBindJSON(&req); err != nil {
    //     c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
    //     return
    // }

    var mediaURL string = ""
	var err error

    chatId := c.PostForm("chat_id")
	senderId := c.PostForm("sender_id")
	text := c.PostForm("text")
    mediaFile, _ := c.FormFile("media")

    if mediaURL == ""{
        if mediaFile != nil {
            ext := filepath.Ext(mediaFile.Filename)
            if ext == "" {
                ext = ".png" 
            }
            randomString := generateRandomString(8)  
            path := "profile_pictures/" + randomString + chatId + ext

            mediaURL, err = utils.UploadFileToSupabase(mediaFile, "profile-pictures", path)
            if err != nil {
                c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload profile picture"})
                return
            }
        }
    }

    req := &pb.SendMessageRequest{
        ChatId: chatId,
        SenderId: senderId,
        Text: text,
        MediaUrl: mediaURL,
    }

    res, _ := client.MessageClient.SendMessage(context.Background(), req)
    if !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// UnsendMessage unsends a previously sent message
// @Summary Unsend a message
// @Description Unsend a previously sent message by providing the message ID
// @Accept json
// @Produce json
// @Param messageid path string true "Message ID to Unsend"
// @Success 200 {object} proto.UnsendMessageResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.UnsendMessageResponse
// @Router /chats/messages/{messageid}/unsend [delete]
func (h *MessageHandler) UnsendMessage(c *gin.Context) {
    messageId := c.Param("messageid")
    if messageId == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Message ID is required"})
        return
    }

    req := &pb.UnsendMessageRequest{
        MessageId: messageId,
    }

    res, _ := client.MessageClient.UnsendMessage(context.Background(), req)
    if !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// GetChatsByUserID retrieves all chats associated with a user ID
// @Summary Get all chats for a specific user
// @Description Retrieve all the chats a specific user is part of
// @Accept json
// @Produce json
// @Param userid path string true "User ID"
// @Success 200 {object} proto.GetChatsByUserIDResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.GetChatsByUserIDResponse
// @Router /chats/{userid} [get]
func (h *MessageHandler) GetChatsByUserID(c *gin.Context) {
    userId := c.Param("userid")
    if userId == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
        return
    }

    req := &pb.GetChatsByUserIDRequest{
		UserId: userId,
    }

    res, _ := client.MessageClient.GetChatsByUserID(context.Background(), req)
    if !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// GetParticipantsByChatID retrieves participants in a specific chat
// @Summary Get participants in a specific chat
// @Description Retrieve the list of participants in a specific chat by providing the chat ID
// @Accept json
// @Produce json
// @Param chatid path string true "Chat ID"
// @Success 200 {object} proto.GetParticipantsByChatIDResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.GetParticipantsByChatIDResponse
// @Router /chats/{chatid}/participants [get]
func (h *MessageHandler) GetParticipantsByChatID(c *gin.Context) {
    chatId := c.Param("chatid")
    if chatId == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Chat ID is required"})
        return
    }

    req := &pb.GetParticipantsByChatIDRequest{
		ChatId: chatId,
    }

    res, _ := client.MessageClient.GetParticipantsByChatID(context.Background(), req)
    if !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// GetMessagesByChatID retrieves all messages from a specific chat
// @Summary Get all messages in a specific chat
// @Description Retrieve all messages from a specific chat by providing the chat ID
// @Accept json
// @Produce json
// @Param chatid path string true "Chat ID"
// @Success 200 {object} proto.GetMessagesByChatIDResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.GetMessagesByChatIDResponse
// @Router /chats/{chatid}/messages [get]
func (h *MessageHandler) GetMessagesByChatID(c *gin.Context) {
    chatId := c.Param("chatid")
    if chatId == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Chat ID is required"})
        return
    }

    req := &pb.GetMessagesByChatIDRequest{
		ChatId: chatId,
    }

    res, _ := client.MessageClient.GetMessagesByChatID(context.Background(), req)
    if !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}

// RemoveParticipant removes a participant from a chat
// @Summary Remove a participant from a chat
// @Description Remove a user from a chat by providing the chat ID and user ID
// @Accept json
// @Produce json
// @Param chatid path string true "Chat ID"
// @Param userid path string true "User ID"
// @Success 200 {object} proto.RemoveParticipantResponse
// @Failure 400 {object} swag_model.ErrorResponse
// @Failure 500 {object} proto.RemoveParticipantResponse
// @Router /chats/{chatid}/participants/{userid} [delete]
func (h *MessageHandler) RemoveParticipant(c *gin.Context) {
    chatId := c.Param("chatid")
    if chatId == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Chat ID is required"})
        return
    }

    userId := c.Param("userid")
    if userId == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "User ID is required"})
        return
    }

    req := &pb.RemoveParticipantRequest{
		ChatId: chatId,
		UserId: userId,
    }

    res, _ := client.MessageClient.RemoveParticipant(context.Background(), req)
    if !res.Success {
        c.JSON(http.StatusInternalServerError, res)
        return
    }

    c.JSON(http.StatusOK, res)
}