package handler

import (
	"context"

	"github.com/Acad600-TPA/WEB-DO-242/backend/thread-service/internal/service"
	pb "github.com/Acad600-TPA/WEB-DO-242/backend/thread-service/proto"
)

type ThreadHandler struct {
    pb.UnimplementedThreadServiceServer
    service *service.ThreadService
}

func NewThreadHandler(service *service.ThreadService) *ThreadHandler {
    return &ThreadHandler{service: service}
}

func (h *ThreadHandler) CreateThread(ctx context.Context, req *pb.CreateThreadRequest) (*pb.CreateThreadResponse, error) {
    res:= h.service.CreateThread(ctx, req)

    return res, nil
}

func (h *ThreadHandler) GetAllThread(ctx context.Context, req *pb.EmptyRequest) (*pb.GetThreadResponse, error) {
    res:= h.service.GetAllThread(ctx)

    return res, nil
}

func (h *ThreadHandler) GetThread(ctx context.Context, req *pb.GetSpecificThreadRequest) (*pb.GetSpecificThreadResponse, error) {
    res:= h.service.GetThread(ctx, req)

    return res, nil
}

func (h *ThreadHandler) GetUserThread(ctx context.Context, req *pb.GetUserThreadRequest) (*pb.GetUserThreadResponse, error) {
    res:= h.service.GetUserThread(ctx, req)

    return res, nil
}

func (h *ThreadHandler) DeleteThread(ctx context.Context, req *pb.DeleteThreadRequest) (*pb.DeleteThreadResponse, error) {
    res:= h.service.DeleteThread(ctx, req)

    return res, nil
}

func (h *ThreadHandler) PinThread(ctx context.Context, req *pb.PinThreadRequest) (*pb.PinThreadResponse, error) {
    res:= h.service.PinThread(ctx, req)

    return res, nil
}

func (h *ThreadHandler) UnpinThread(ctx context.Context, req *pb.UnpinThreadRequest) (*pb.UnpinThreadResponse, error) {
    res:= h.service.UnpinThread(ctx, req)

    return res, nil
}

//Bookmark
func (h *ThreadHandler) SetBookmark(ctx context.Context, req *pb.SetBookmarkRequest) (*pb.SetBookmarkResponse, error) {
    res:= h.service.SetBookmark(ctx, req)

    return res, nil
}

func (h *ThreadHandler) GetAllBookmark(ctx context.Context, req *pb.GetAllBookmarkRequest) (*pb.GetAllBookmarkResponse, error) {
    res:= h.service.GetAllBookmark(ctx, req)

    return res, nil
}

func (h *ThreadHandler) GetBookmark(ctx context.Context, req *pb.GetBookmarkRequest) (*pb.GetBookmarkResponse, error) {
    res:= h.service.GetBookmark(ctx, req)

    return res, nil
}

func (h *ThreadHandler) RemoveBookmark(ctx context.Context, req *pb.RemoveBookmarkRequest) (*pb.RemoveBookmarkResponse, error) {
    res:= h.service.RemoveBookmark(ctx, req)

    return res, nil
}

//Like
func (h *ThreadHandler) SetLike(ctx context.Context, req *pb.SetLikeRequest) (*pb.SetLikeResponse, error) {
    res:= h.service.SetLike(ctx, req)

    return res, nil
}

func (h *ThreadHandler) GetLike(ctx context.Context, req *pb.GetLikeRequest) (*pb.GetLikeResponse, error) {
    res:= h.service.GetLike(ctx, req)

    return res, nil
}

func (h *ThreadHandler) GetAllLike(ctx context.Context, req *pb.GetAllLikeRequest) (*pb.GetAllLikeResponse, error) {
    res:= h.service.GetAllLike(ctx, req)

    return res, nil
}

func (h *ThreadHandler) GetLikeByThread(ctx context.Context, req *pb.GetLikeByThreadRequest) (*pb.GetLikeByThreadResponse, error) {
    res:= h.service.GetLikeByThread(ctx, req)

    return res, nil
}

func (h *ThreadHandler) GetLikeByReply(ctx context.Context, req *pb.GetLikeByReplyRequest) (*pb.GetLikeByReplyResponse, error) {
    res:= h.service.GetLikeByReply(ctx, req)

    return res, nil
}

func (h *ThreadHandler) RemoveLikeByThread(ctx context.Context, req *pb.RemoveLikeByThreadRequest) (*pb.RemoveLikeByThreadResponse, error) {
    res:= h.service.RemoveLikeByThread(ctx, req)

    return res, nil
}

func (h *ThreadHandler) RemoveLikeByReply(ctx context.Context, req *pb.RemoveLikeByReplyRequest) (*pb.RemoveLikeByReplyResponse, error) {
    res:= h.service.RemoveLikeByReply(ctx, req)

    return res, nil
}

//Repost
func (h *ThreadHandler) SetRepost(ctx context.Context, req *pb.SetRepostRequest) (*pb.SetRepostResponse, error) {
    res:= h.service.SetRepost(ctx, req)

    return res, nil
}

func (h *ThreadHandler) GetAllRepost(ctx context.Context, req *pb.GetAllRepostRequest) (*pb.GetAllRepostResponse, error) {
    res:= h.service.GetAllRepost(ctx, req)

    return res, nil
}

func (h *ThreadHandler) GetRepost(ctx context.Context, req *pb.GetRepostRequest) (*pb.GetRepostResponse, error) {
    res:= h.service.GetRepost(ctx, req)

    return res, nil
}

func (h *ThreadHandler) GetRepostCount(ctx context.Context, req *pb.GetRepostCountRequest) (*pb.GetRepostCountResponse, error) {
    res:= h.service.GetRepostCount(ctx, req)

    return res, nil
}

func (h *ThreadHandler) RemoveRepost(ctx context.Context, req *pb.RemoveRepostRequest) (*pb.RemoveRepostResponse, error) {
    res:= h.service.RemoveRepost(ctx, req)

    return res, nil
}

//Reply
func (h *ThreadHandler) CreateReply(ctx context.Context, req *pb.CreateReplyRequest) (*pb.CreateReplyResponse, error) {
    res:= h.service.CreateReply(ctx, req)

    return res, nil
}

func (h *ThreadHandler) GetReplyByUser(ctx context.Context, req *pb.GetReplyByUserRequest) (*pb.GetReplyByUserResponse, error) {
    res:= h.service.GetReplyByUser(ctx, req)

    return res, nil
}

func (h *ThreadHandler) GetUserReply(ctx context.Context, req *pb.GetUserReplyRequest) (*pb.GetUserReplyResponse, error) {
    res:= h.service.GetUserReply(ctx, req)

    return res, nil
}

func (h *ThreadHandler) GetReplyByParent(ctx context.Context, req *pb.GetReplyByParentRequest) (*pb.GetReplyByParentResponse, error) {
    res:= h.service.GetReplyByParent(ctx, req)

    return res, nil
}

func (h *ThreadHandler) GetReplyCountByThread(ctx context.Context, req *pb.GetReplyCountByThreadRequest) (*pb.GetReplyCountByThreadResponse, error) {
    res:= h.service.GetReplyCountByThread(ctx, req)

    return res, nil
}

//Vote
func (h *ThreadHandler) CheckVote(ctx context.Context, req *pb.CheckVoteRequest) (*pb.CheckVoteResponse, error) {
    res:= h.service.CheckVote(ctx, req)

    return res, nil
}

func (h *ThreadHandler) Vote(ctx context.Context, req *pb.VoteRequest) (*pb.VoteResponse, error) {
    res:= h.service.Vote(ctx, req)

    return res, nil
}

func (h *ThreadHandler) GetThreadCategories(ctx context.Context, req *pb.EmptyRequest) (*pb.GetThreadCategoriesResponse, error) {
    res, _ := h.service.GetThreadCategories(ctx)

    return res, nil
}

func (h *ThreadHandler) UpdateThreadCategory(ctx context.Context, req *pb.UpdateThreadCategoryRequest) (*pb.BaseResponseThread, error) {
    res, _ := h.service.UpdateThreadCategory(ctx, req)

    return res, nil
}

func (h *ThreadHandler) DeleteThreadCategory(ctx context.Context, req *pb.DeleteThreadCategoryRequest) (*pb.BaseResponseThread, error) {
    res, _ := h.service.DeleteThreadCategory(ctx, req)

    return res, nil
}

func (h *ThreadHandler) CreateThreadCategory(ctx context.Context, req *pb.CreateThreadCategoryRequest) (*pb.BaseResponseThread, error) {
    res, _ := h.service.CreateThreadCategory(ctx, req)

    return res, nil
}
