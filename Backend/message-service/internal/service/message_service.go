package service

import (
	"context"
	"time"

	"github.com/Acad600-TPA/WEB-DO-242/backend/message-service/internal/model"
	"github.com/Acad600-TPA/WEB-DO-242/backend/message-service/internal/repository"
	"github.com/Acad600-TPA/WEB-DO-242/backend/message-service/internal/utils"
	pb "github.com/Acad600-TPA/WEB-DO-242/backend/message-service/proto"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type MessageService struct {
    chat_repo *repository.ChatRepository
	participant_repo *repository.ParticipantRepository
	message_repo *repository.MessageRepository
	cache *redis.Client
}

func NewMessageService(chat_repo *repository.ChatRepository, participant_repo *repository.ParticipantRepository, message_repo *repository.MessageRepository, cache *redis.Client) *MessageService {
    return &MessageService{
		chat_repo: chat_repo,
		participant_repo: participant_repo,
		message_repo: message_repo,
        cache: cache,
    }
}

func (s *MessageService) CreateChat(ctx context.Context, req *pb.CreateChatRequest) (*pb.CreateChatResponse, error) {
	chatId := uuid.New().String()
	chat := &model.Chat{
		ID: chatId,
		CreatedAt: time.Now(),
		IsGroup: req.IsGroup,
	}
	if(chat.IsGroup){
		chat.Name = &req.Name
	}
	err := s.chat_repo.CreateChat(ctx, chat)
	if err != nil {
		utils.Logger.Error("Failed to create chats: ", zap.Error(err))
		return &pb.CreateChatResponse{
			Success: false,
			Message: "Failed to create chat",
		}, nil
	}

	for _, user := range req.UserId {
		participant := &model.ChatParticipant{
			ChatID: chat.ID,
			UserID: user,
		}
		err := s.participant_repo.AddParticipant(ctx, participant)
		if err != nil {
			utils.Logger.Error("Failed to add participant (create chat): ", zap.Error(err))
			return &pb.CreateChatResponse{
				Success: false,
				Message: "Failed to add participant (create chat)",
			}, nil
		}
	}

	return &pb.CreateChatResponse{
		Success: true,
		Message: "Chat created successfully",
	}, nil
}

func (s *MessageService) GetChatsByUserID(ctx context.Context, req *pb.GetChatsByUserIDRequest) (*pb.GetChatsByUserIDResponse, error) {
	chats, err := s.chat_repo.GetChatsByUserID(ctx, req.UserId)
	if err != nil {
		utils.Logger.Error("Failed to get chats: ", zap.Error(err))
		return &pb.GetChatsByUserIDResponse{
			Success: false,
			Message: "Failed to get chats",
		}, nil
	}

	var chatProtos []*pb.Chat
	for _, chat := range chats {
		chatPb := &pb.Chat{
			Id: chat.ID,
			CreatedAt: chat.CreatedAt.String(),
			IsGroup: chat.IsGroup,
		}
		if chatPb.IsGroup{
			chatPb.Name = *chat.Name
		}
		chatProtos = append(chatProtos, chatPb)
	}

	return &pb.GetChatsByUserIDResponse{
		Success: true,
		Message: "Chats retrieved successfully",
		Chats:   chatProtos,
	}, nil
}

func (s *MessageService) GetParticipantsByChatID(ctx context.Context, req *pb.GetParticipantsByChatIDRequest) (*pb.GetParticipantsByChatIDResponse, error) {
	participants, err := s.participant_repo.GetParticipantsByChatID(ctx, req.ChatId)
	if err != nil {
		utils.Logger.Error("Failed to get participant: ", zap.Error(err))
		return &pb.GetParticipantsByChatIDResponse{
			Success: false,
			Message: "Failed to get participant",
		}, nil
	}

	var participantProtos []*pb.ChatParticipant
	for _, participant := range participants {
		participantProtos = append(participantProtos, &pb.ChatParticipant{
			ChatId: req.ChatId,
			UserId: participant.UserID,
		})
	}

	return &pb.GetParticipantsByChatIDResponse{
		Success:    true,
		Message:    "Participants retrieved successfully",
		Participants: participantProtos,
	}, nil
}

func (s *MessageService) AddParticipant(ctx context.Context, req *pb.AddParticipantRequest) (*pb.AddParticipantResponse, error) {
	participant := &model.ChatParticipant{
		ChatID: req.ChatId,
		UserID: req.UserId,
	}
	
	err := s.participant_repo.AddParticipant(ctx, participant)
	if err != nil {
		utils.Logger.Error("Failed to add participant: ", zap.Error(err))
		return &pb.AddParticipantResponse{
			Success: false,
			Message: "Failed to add participant",
		}, nil
	}

	return &pb.AddParticipantResponse{
		Success: true,
		Message: "Participant added successfully",
	}, nil
}

func (s *MessageService) RemoveParticipant(ctx context.Context, req *pb.RemoveParticipantRequest) (*pb.RemoveParticipantResponse, error) {
	err := s.participant_repo.RemoveParticipant(ctx, req.ChatId, req.UserId)
	if err != nil {
		utils.Logger.Error("Failed to remove participant: ", zap.Error(err))
		return &pb.RemoveParticipantResponse{
			Success: false,
			Message: "Failed to remove participant",
		}, nil
	}

	return &pb.RemoveParticipantResponse{
		Success: true,
		Message: "Participant removed successfully",
	}, nil
}

func (s *MessageService) GetMessagesByChatID(ctx context.Context, req *pb.GetMessagesByChatIDRequest) (*pb.GetMessagesByChatIDResponse, error) {
	messages, err := s.message_repo.GetMessagesByChatID(ctx, req.ChatId)
	if err != nil {
		utils.Logger.Error("Failed to retrieve  message: ", zap.Error(err))
		return &pb.GetMessagesByChatIDResponse{
			Success: false,
			Message: "Failed to retrieve messages",
		}, nil
	}

	var messageProtos []*pb.Message
	for _, msg := range messages {
		messagePb := &pb.Message{
			Id:        msg.ID,
			SenderId:  msg.SenderID,
			Text:      msg.Text,
			SentAt:    msg.SentAt.String(),
		}
		if msg.MediaURL != nil {
			messagePb.MediaUrl = *msg.MediaURL
		}
		if(msg.UnsentAt != nil){
			messagePb.UnsentAt =  msg.UnsentAt.String()
		}
		messageProtos = append(messageProtos, messagePb)
	}

	return &pb.GetMessagesByChatIDResponse{
		Success: true,
		Message: "Messages retrieved successfully",
		Messages: messageProtos,
	}, nil
}

func (s *MessageService) SendMessage(ctx context.Context, req *pb.SendMessageRequest) (*pb.SendMessageResponse, error) {
	message := &model.Message{
		ID: 	  uuid.New().String(),
		ChatID:   req.ChatId,
		SenderID: req.SenderId,
		Text:     req.Text,
		MediaURL: &req.MediaUrl,
	}

	err := s.message_repo.CreateMessage(ctx, message)
	if err != nil {
		utils.Logger.Error("Message failed to send: ", zap.Error(err))
		return &pb.SendMessageResponse{
			Success: false,
			Message: "Message failed to send",
		}, nil
	}

	return &pb.SendMessageResponse{
		Success: true,
		Message: "Message sent successfully",
	}, nil
}

func (s *MessageService) UnsendMessage(ctx context.Context, req *pb.UnsendMessageRequest) (*pb.UnsendMessageResponse, error) {
	err := s.message_repo.UnsendMessage(ctx, req.MessageId)
	if err != nil {
		utils.Logger.Error("Failed to unsend message: ", zap.Error(err))
		return &pb.UnsendMessageResponse{
			Success: false,
			Message: "Message unsent failed",
		}, nil
	}

	return &pb.UnsendMessageResponse{
		Success: true,
		Message: "Message unsent successfully",
	}, nil
}
