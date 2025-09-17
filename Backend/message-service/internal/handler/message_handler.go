package handler

import (
	"context"

	"github.com/Acad600-TPA/WEB-DO-242/backend/message-service/internal/service"
	pb "github.com/Acad600-TPA/WEB-DO-242/backend/message-service/proto"
)

type MessageHandler struct {
    pb.UnimplementedMessageServiceServer
    service *service.MessageService
}

func NewMessageHandler(service *service.MessageService) *MessageHandler {
    return &MessageHandler{service: service}
}

func (h *MessageHandler) CreateChat(ctx context.Context, req *pb.CreateChatRequest) (*pb.CreateChatResponse, error) {
    res, _ := h.service.CreateChat(ctx, req)

    return res, nil
}

func (h *MessageHandler) GetChatsByUserID(ctx context.Context, req *pb.GetChatsByUserIDRequest) (*pb.GetChatsByUserIDResponse, error) {
    res, _ := h.service.GetChatsByUserID(ctx, req)

    return res, nil
}

func (h *MessageHandler) GetParticipantsByChatID(ctx context.Context, req *pb.GetParticipantsByChatIDRequest) (*pb.GetParticipantsByChatIDResponse, error) {
    res, _ := h.service.GetParticipantsByChatID(ctx, req)

    return res, nil
}

func (h *MessageHandler) AddParticipant(ctx context.Context, req *pb.AddParticipantRequest) (*pb.AddParticipantResponse, error) {
    res, _ := h.service.AddParticipant(ctx, req)

    return res, nil
}

func (h *MessageHandler) RemoveParticipant(ctx context.Context, req *pb.RemoveParticipantRequest) (*pb.RemoveParticipantResponse, error) {
    res, _ := h.service.RemoveParticipant(ctx, req)

    return res, nil
}

func (h *MessageHandler) GetMessagesByChatID(ctx context.Context, req *pb.GetMessagesByChatIDRequest) (*pb.GetMessagesByChatIDResponse, error) {
    res, _ := h.service.GetMessagesByChatID(ctx, req)

    return res, nil
}

func (h *MessageHandler) SendMessage(ctx context.Context, req *pb.SendMessageRequest) (*pb.SendMessageResponse, error) {
    res, _ := h.service.SendMessage(ctx, req)

    return res, nil
}

func (h *MessageHandler) UnsendMessage(ctx context.Context, req *pb.UnsendMessageRequest) (*pb.UnsendMessageResponse, error) {
    res, _ := h.service.UnsendMessage(ctx, req)

    return res, nil
}
