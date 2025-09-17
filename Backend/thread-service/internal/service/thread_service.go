package service

import (
	"context"
	"time"

	"github.com/Acad600-TPA/WEB-DO-242/backend/thread-service/internal/model"
	"github.com/Acad600-TPA/WEB-DO-242/backend/thread-service/internal/repository"
	"github.com/Acad600-TPA/WEB-DO-242/backend/thread-service/internal/utils"
	pb "github.com/Acad600-TPA/WEB-DO-242/backend/thread-service/proto"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type ThreadService struct {
    reply_repo *repository.ReplyRepository
    like_repo  *repository.LikeRepository
    bookmark_repo  *repository.BookmarkRepository
    repost_repo  *repository.RepostRepository
    pollVote_repo  *repository.PollVoteRepository
    poll_repo  *repository.PollRepository
    thread_repo  *repository.ThreadRepository
    category_repo *repository.CategoryRepository
    cache *redis.Client
}

func NewThreadService(reply_repo *repository.ReplyRepository, like_repo *repository.LikeRepository, bookmark_repo  *repository.BookmarkRepository, repost_repo  *repository.RepostRepository, pollVote_repo *repository.PollVoteRepository,poll_repo *repository.PollRepository,thread_repo *repository.ThreadRepository, category_repo *repository.CategoryRepository, cache *redis.Client) *ThreadService {
    return &ThreadService{
        reply_repo: reply_repo,
        like_repo: like_repo,
        bookmark_repo: bookmark_repo,
        repost_repo: repost_repo,
        pollVote_repo: pollVote_repo,
        poll_repo: poll_repo,
        thread_repo:  thread_repo,
        category_repo: category_repo,
        cache: cache,
    }
}

func (s *ThreadService) CreateThread(ctx context.Context, req *pb.CreateThreadRequest) (*pb.CreateThreadResponse) {
    id := uuid.New().String()

    var scheduledPostAt *time.Time
    if req.ScheduledPostAt != "" {
        t, err := time.Parse(time.RFC3339, req.ScheduledPostAt)
        if err != nil {
            utils.Logger.Error("Failed to convert scheduled post time", zap.Error(err))
            return &pb.CreateThreadResponse{
                Success: false,
                Message: "Failed to convert scheduled post time",
            }
        }
        scheduledPostAt = &t
    }

    thread := &model.Thread{
        ID:                         id,
        UserID:                     req.UserId,
        Content:                    req.Content,
        MediaURLs:                  req.MediaUrls,
        IsAdvertisement:            req.IsAdvertisement,
        ScheduledPostAt:            scheduledPostAt,
        ReplyPermission:            req.ReplyPermission,
        PostedInCommunityID:        &req.PostedInCommunityId,
        Categories:                 req.Categories,
    }

    if err := s.thread_repo.CreateThread(ctx, thread); err != nil {
        utils.Logger.Error("Failed to create thread", zap.Error(err))
        return &pb.CreateThreadResponse{
            Success: false,
            Message: "Failed to create thread",
        }
    }

    if(req.ThreadType == "poll"){
        poll_id := uuid.New().String()

        var expireAt time.Time
        if req.PollExpireAt != "" {
            t, err := time.Parse(time.RFC3339, req.PollExpireAt)
            if err != nil {
                utils.Logger.Error("Failed to convert poll expired time", zap.Error(err))
                return &pb.CreateThreadResponse{
                    Success: false,
                    Message: "Failed to convert poll expired time",
                }
            }
            expireAt = t
        }

        poll := &model.Poll{
            ID: poll_id,
            ThreadID: thread.ID,
            Options: req.PollOptions,
            ExpireAt: expireAt,
        }
        
        if err := s.poll_repo.CreatePoll(ctx, poll); err != nil {
            utils.Logger.Error("Failed to create poll", zap.Error(err))
            return &pb.CreateThreadResponse{
                Success: false,
                Message: "Failed to create poll",
            }
        }
    }

    utils.Logger.Info("Thread created successfully", zap.String("thread_id", thread.ID))
    return &pb.CreateThreadResponse{
        Success: true,
        Message: "Thread created successfully",
    }
}

func (s *ThreadService) GetAllThread(ctx context.Context) (*pb.GetThreadResponse) {
    var threads []*model.Thread
    var err error

    threads, err = s.thread_repo.GetAllThreads(ctx)

    if err != nil {
        utils.Logger.Error("Failed to get all threads", zap.Error(err))
        return &pb.GetThreadResponse{
            Success: false,
            Message: "Failed to get all threads",
        }
    }

    var pbThreads []*pb.Thread
    for _, thread := range threads {
        reply, _ := s.reply_repo.CheckReply(ctx, thread.ID)

        if(reply != nil && reply.ID != ""){
            utils.Logger.Info("Thread has replies, skipping thread", zap.String("thread_id", thread.ID))
            utils.Logger.Info("Thread Reply", zap.Any("Reply", reply))
            continue;
        }

        pbThread := s.GetThreadByID(ctx, thread.ID)
        pbThreads = append(pbThreads, pbThread)
    }

    utils.Logger.Info("Thread retrieved successfully")
    return &pb.GetThreadResponse{
        Success: true,
        Message: "Threads retrieved successfully",
        Thread: pbThreads,
    }
}

func (s *ThreadService) GetThread(ctx context.Context, req *pb.GetSpecificThreadRequest) (*pb.GetSpecificThreadResponse) {
    pbThread := s.GetThreadByID(ctx, req.ThreadId);

    utils.Logger.Info("Thread retrieved successfully")
    return &pb.GetSpecificThreadResponse{
        Success: true,
        Message: "Threads retrieved successfully",
        Thread: pbThread,
    }
}

func (s *ThreadService) GetUserThread(ctx context.Context, req *pb.GetUserThreadRequest) (*pb.GetUserThreadResponse) {
    var threads []*model.Thread
    var err error

    threads, err = s.thread_repo.GetThreadByUser(ctx, req.UserId)

    if err != nil {
        utils.Logger.Error("Failed to get all threads", zap.Error(err))
        return &pb.GetUserThreadResponse{
            Success: false,
            Message: "Failed to get all threads",
        }
    }

    var pbThreads []*pb.Thread
    for _, thread := range threads {
        reply, _ := s.reply_repo.CheckReply(ctx, thread.ID)

        if(reply != nil && reply.ID != ""){
            utils.Logger.Info("Thread has replies, skipping thread", zap.String("thread_id", thread.ID))
            utils.Logger.Info("Thread Reply", zap.Any("Reply", reply))
            continue;
        }

        pbThreads = append(pbThreads, s.GetThreadByID(ctx, thread.ID))
    }

    utils.Logger.Info("Threads by user retrieved successfully")
    return &pb.GetUserThreadResponse{
        Success: true,
        Message: "Threads by user retrieved successfully",
        Thread: pbThreads,
    }
}

func (s *ThreadService) DeleteThread(ctx context.Context, req *pb.DeleteThreadRequest) (*pb.DeleteThreadResponse) {
    
    err := s.thread_repo.RemoveThreadById(ctx, req.ThreadId)

    if err != nil {
        utils.Logger.Error("Failed to remove thread", zap.Error(err))
        return &pb.DeleteThreadResponse{
            Success: false,
            Message: "Failed to remove thread",
        }
    }

    replies, err := s.reply_repo.GetReplyByThread(ctx, req.ThreadId)

    for _, reply := range replies {
        err := s.thread_repo.RemoveThreadById(ctx, reply.ID)

        if err != nil {
            utils.Logger.Error("Failed to remove reply (thread table)", zap.Error(err))
            return &pb.DeleteThreadResponse{
                Success: false,
                Message: "Failed to remove reply (thread table)",
            }
        }
    }

    err = s.reply_repo.RemoveReplyById(ctx, req.ThreadId)

    if err != nil {
        utils.Logger.Error("Failed to remove reply (reply table)", zap.Error(err))
        return &pb.DeleteThreadResponse{
            Success: false,
            Message: "Failed to remove reply (reply table)",
        }
    }

    utils.Logger.Info("Thread removed successfully")
    return &pb.DeleteThreadResponse{
        Success: true,
        Message: "Threads removed successfully",
    }
}


func (s *ThreadService) PinThread(ctx context.Context, req *pb.PinThreadRequest) (*pb.PinThreadResponse) {
    
    err := s.thread_repo.PinThreadById(ctx, req.ThreadId)

    if err != nil {
        utils.Logger.Error("Failed to pin thread", zap.Error(err))
        return &pb.PinThreadResponse{
            Success: false,
            Message: "Failed to pin thread",
        }
    }

    utils.Logger.Info("Thread pinned successfully")
    return &pb.PinThreadResponse{
        Success: true,
        Message: "Threads pinned successfully",
    }
}

func (s *ThreadService) UnpinThread(ctx context.Context, req *pb.UnpinThreadRequest) (*pb.UnpinThreadResponse) {
    
    err := s.thread_repo.UnpinThreadById(ctx, req.ThreadId)

    if err != nil {
        utils.Logger.Error("Failed to unpin thread", zap.Error(err))
        return &pb.UnpinThreadResponse{
            Success: false,
            Message: "Failed to unpin thread",
        }
    }

    utils.Logger.Info("Thread unpinned successfully")
    return &pb.UnpinThreadResponse{
        Success: true,
        Message: "Threads unpinned successfully",
    }
}


//Bookmark
func (s *ThreadService) SetBookmark(ctx context.Context, req *pb.SetBookmarkRequest) (*pb.SetBookmarkResponse) {
    id := uuid.New().String()
	bookmark := &model.Bookmark{
        ID: id,
		UserID:  req.UserId,
		ThreadID: req.ThreadId,
	}

	err := s.bookmark_repo.CreateBookmark(ctx, bookmark)
	if err != nil {
		utils.Logger.Error("Failed to create bookmark", zap.Error(err))
		return &pb.SetBookmarkResponse{
			Success: false,
			Message: "Failed to create bookmark",
		}
	}

    utils.Logger.Info("Bookmark created successfully", zap.String("thread_id", bookmark.ID))
	return &pb.SetBookmarkResponse{
		Success: true,
		Message: "Bookmark created successfully",
	}
}

func (s *ThreadService) GetAllBookmark(ctx context.Context, req *pb.GetAllBookmarkRequest) (*pb.GetAllBookmarkResponse) {
	bookmarks, err := s.bookmark_repo.GetBookmarkByUser(ctx, req.UserId)
	if err != nil {
		utils.Logger.Error("Failed to get all bookmarks", zap.Error(err))
		return &pb.GetAllBookmarkResponse{
			Success: false,
			Message: "Failed to retrieve all bookmarks",
		}
	}

    var threads []*pb.Thread
    for _, bookmark := range bookmarks{
        thread := s.GetThreadByID(ctx, bookmark.ThreadID)
        threads = append(threads, thread)
    }

    utils.Logger.Info("Bookmarks retrieved successfully", zap.String("user_id", req.UserId))
	return &pb.GetAllBookmarkResponse{
		Success: true,
		Message: "Bookmarks retrieved successfully",
        Thread: threads,
	}
}

func (s *ThreadService) GetBookmark(ctx context.Context, req *pb.GetBookmarkRequest) (*pb.GetBookmarkResponse) {
	bookmark, err := s.bookmark_repo.GetBookmarkByUserThread(ctx, req.UserId, req.ThreadId)
	if err != nil {
		utils.Logger.Error("Failed to get bookmark by user", zap.Error(err))
		return &pb.GetBookmarkResponse{
			Success: false,
			Message: "Bookmark not found",
		}
	}

    if(bookmark != nil){
        utils.Logger.Info("Bookmark found with id:", zap.String("bookmark_id", bookmark.ID))
        return &pb.GetBookmarkResponse{
            Success: true,
            Message: "Bookmark found",
        }
    }else{
        utils.Logger.Info("Bookmark not found:", zap.String("bookmark_id", req.ThreadId), zap.String("user_id", req.UserId))
        return &pb.GetBookmarkResponse{
            Success: false,
            Message: "Bookmark not found",
        }
    }
}

func (s *ThreadService) RemoveBookmark(ctx context.Context, req *pb.RemoveBookmarkRequest) (*pb.RemoveBookmarkResponse) {
    err := s.bookmark_repo.RemoveBookmark(ctx, req.UserId, req.ThreadId)
    
	if err != nil {
		utils.Logger.Error("Failed to remove bookmark", zap.Error(err))
		return &pb.RemoveBookmarkResponse{
			Success: false,
			Message: "Failed to remove bookmark",
		}
	}

    utils.Logger.Info("Bookmark removed successfully", zap.String("thread_id", req.ThreadId), zap.String("user_id", req.UserId))
	return &pb.RemoveBookmarkResponse{
		Success: true,
        Message: "Bookmark removed successfully",
	}
} 

//Like
func (s *ThreadService) SetLike(ctx context.Context, req *pb.SetLikeRequest) (*pb.SetLikeResponse) {
    Id := uuid.New().String()
	like := &model.Like{
        ID: Id,
		UserID:  req.UserId,
	}

    if req.ThreadId != "" {
        like.ThreadID = &req.ThreadId
    } else {
        like.ThreadID = nil
    }

    if req.ReplyId != "" {
        like.ReplyID = &req.ReplyId
    } else {
        like.ReplyID = nil
    }

	err := s.like_repo.CreateLike(ctx, like)
	if err != nil {
		utils.Logger.Error("Failed to create like", zap.Error(err))
		return &pb.SetLikeResponse{
			Success: false,
			Message: "Failed to create like",
		}
	}

    utils.Logger.Info("Like created successfully", zap.String("like_id", like.ID))
	return &pb.SetLikeResponse{
		Success: true,
		Message: "Like created successfully",
	}
}

func (s *ThreadService) GetLike(ctx context.Context, req *pb.GetLikeRequest) (*pb.GetLikeResponse) {
	like, err := s.like_repo.GetLikeByUserThread(ctx, req.UserId, req.ThreadId)
	if err != nil {
		utils.Logger.Error("Failed to get like for thread", zap.Error(err))
		return &pb.GetLikeResponse{
			Success: false,
			Message: "Failed to retrieve like for thread",
		}
	}

    if(like != nil){
        utils.Logger.Info("Repost retrieved successfully", zap.String("thread_id", req.ThreadId))
        return &pb.GetLikeResponse{
            Success: true,
            Message: "Like retrieved successfully",
        }
    }else{
        utils.Logger.Info("Repost not found", zap.String("thread_id", req.ThreadId))
        return &pb.GetLikeResponse{
            Success: false,
            Message: "Like not found",
        }
    }
}

func (s *ThreadService) GetAllLike(ctx context.Context, req *pb.GetAllLikeRequest) (*pb.GetAllLikeResponse) {
	likes, err := s.like_repo.GetLikeByUser(ctx, req.UserId)
	if err != nil {
		utils.Logger.Error("Failed to get likes by user", zap.Error(err))
		return &pb.GetAllLikeResponse{
			Success: false,
			Message: "Failed to retrieve likes by user",
		}
	}

    var threads []*pb.Thread
    for _, like := range likes{
        thread := s.GetThreadByID(ctx, *like.ThreadID)
        threads = append(threads, thread)
    }

    utils.Logger.Info("Like created successfully by user", zap.String("user_id", req.UserId))
	return &pb.GetAllLikeResponse{
		Success: true,
		Message: "Likes retrieved successfully",
        Thread: threads,
	}
}

func (s *ThreadService) GetLikeByThread(ctx context.Context, req *pb.GetLikeByThreadRequest) (*pb.GetLikeByThreadResponse) {

    likeCount, err := s.like_repo.GetLikeByThread(ctx, req.ThreadId)
	if err != nil {
		utils.Logger.Error("Failed to get like count for thread", zap.Error(err))
		return &pb.GetLikeByThreadResponse{
			Success: false,
			Message: "Failed to retrieve like count for thread",
		}
	}

    utils.Logger.Info("Like count for thread retrieved successfully", zap.String("thread_id", req.ThreadId))
	return &pb.GetLikeByThreadResponse{
		Success: true,
        Message: "Like count for thread retrieved successfully",
		Like: likeCount,
	}
}

func (s *ThreadService) GetLikeByReply(ctx context.Context, req *pb.GetLikeByReplyRequest) (*pb.GetLikeByReplyResponse) {

    likeCount, err := s.like_repo.GetLikeByReply(ctx, req.ReplyId)
	if err != nil {
		utils.Logger.Error("Failed to get like count for reply", zap.Error(err))
		return &pb.GetLikeByReplyResponse{
			Success: false,
			Message: "Failed to retrieve like count for reply",
		}
	}

    utils.Logger.Info("Like count for reply retrieved successfully", zap.String("reply_id", req.ReplyId))
	return &pb.GetLikeByReplyResponse{
		Success: true,
        Message: "Like count for reply retrieved successfully",
		Like: likeCount,
	}
}

func (s *ThreadService) RemoveLikeByThread(ctx context.Context, req *pb.RemoveLikeByThreadRequest) (*pb.RemoveLikeByThreadResponse) {
    err := s.like_repo.RemoveLikeByThread(ctx, req.UserId, req.ThreadId)
    
	if err != nil {
		utils.Logger.Error("Failed to remove like by thread", zap.Error(err))
		return &pb.RemoveLikeByThreadResponse{
			Success: false,
			Message: "Failed to remove like by thread",
		}
	}

    utils.Logger.Info("Like by thread removed successfully", zap.String("thread_id", req.ThreadId))
	return &pb.RemoveLikeByThreadResponse{
		Success: true,
        Message: "Like by thread removed successfully",
	}
} 

func (s *ThreadService) RemoveLikeByReply(ctx context.Context, req *pb.RemoveLikeByReplyRequest) (*pb.RemoveLikeByReplyResponse) {
    err := s.like_repo.RemoveLikeByReply(ctx, req.UserId, req.ReplyId)
    
	if err != nil {
		utils.Logger.Error("Failed to remove like by reply", zap.Error(err))
		return &pb.RemoveLikeByReplyResponse{
			Success: false,
			Message: "Failed to remove like by reply",
		}
	}

    utils.Logger.Info("Like by reply removed successfully", zap.String("reply_id", req.ReplyId))
	return &pb.RemoveLikeByReplyResponse{
		Success: true,
        Message: "Like by reply removed successfully",
	}
} 

// Repost
func (s *ThreadService) SetRepost(ctx context.Context, req *pb.SetRepostRequest) (*pb.SetRepostResponse) {
    id := uuid.New().String()
	repost := &model.Repost{
        ID: id,
		UserID:  req.UserId,
		ThreadID: req.ThreadId,
	}

	err := s.repost_repo.CreateRepost(ctx, repost)
	if err != nil {
		utils.Logger.Error("Failed to create repost", zap.Error(err))
		return &pb.SetRepostResponse{
			Success: false,
			Message: "Failed to create repost",
		}
	}

    utils.Logger.Info("Repost created successfully", zap.String("repost_id", repost.ID))
	return &pb.SetRepostResponse{
		Success: true,
		Message: "Repost created successfully",
	}
}

func (s *ThreadService) GetAllRepost(ctx context.Context, req *pb.GetAllRepostRequest) (*pb.GetAllRepostResponse) {
	reposts, err := s.repost_repo.GetRepostByUser(ctx, req.UserId)
	if err != nil {
		utils.Logger.Error("Failed to get reposts from user", zap.Error(err))
		return &pb.GetAllRepostResponse{
			Success: false,
			Message: "Failed to retrieve reposts from user",
		}
	}

    var threads []*pb.Thread
    for _, repost := range reposts{
        thread := s.GetThreadByID(ctx, repost.ThreadID)
        threads = append(threads, thread)
    }

    utils.Logger.Info("Reposts retrieved successfully", zap.String("repost_id", req.UserId))
	return &pb.GetAllRepostResponse{
		Success: true,
        Message: "Reposts by user retrieved successfully",
		Thread: threads,
	}
}

func (s *ThreadService) GetRepost(ctx context.Context, req *pb.GetRepostRequest) (*pb.GetRepostResponse) {
	repost, err := s.repost_repo.GetRepostByUserThread(ctx, req.UserId, req.ThreadId)
	if err != nil {
		utils.Logger.Error("Failed to get repost for thread", zap.Error(err))
		return &pb.GetRepostResponse{
			Success: false,
			Message: "Failed to retrieve repost for thread",
		}
	}

    if(repost != nil){
        utils.Logger.Info("Repost retrieved successfully", zap.String("thread_id", req.ThreadId))
        return &pb.GetRepostResponse{
            Success: true,
            Message: "Repost retrieved successfully",
        }
    }else{
        utils.Logger.Info("Repost not found", zap.String("thread_id", req.ThreadId))
        return &pb.GetRepostResponse{
            Success: false,
            Message: "Repost not found",
        }
    }
}

func (s *ThreadService) GetRepostCount(ctx context.Context, req *pb.GetRepostCountRequest) (*pb.GetRepostCountResponse) {
    repostCount, err := s.repost_repo.GetRepostCountByThread(ctx, req.ThreadId)
    
	if err != nil {
		utils.Logger.Error("Failed to get repost count for thread", zap.Error(err))
		return &pb.GetRepostCountResponse{
			Success: false,
			Message: "Failed to retrieve repost count",
		}
	}

    utils.Logger.Info("Repost count retrieved successfully", zap.String("thread_id", req.ThreadId))
	return &pb.GetRepostCountResponse{
		Success: true,
        Message: "Repost count retrieved successfully",
        Repost: repostCount,
	}
}

func (s *ThreadService) RemoveRepost(ctx context.Context, req *pb.RemoveRepostRequest) (*pb.RemoveRepostResponse) {
    err := s.repost_repo.RemoveRepost(ctx, req.UserId, req.ThreadId)
    
	if err != nil {
		utils.Logger.Error("Failed to remove repost", zap.Error(err))
		return &pb.RemoveRepostResponse{
			Success: false,
			Message: "Failed to remove repost",
		}
	}

    utils.Logger.Info("Repost removed successfully", zap.String("thread_id", req.ThreadId), zap.String("user_id", req.UserId))
	return &pb.RemoveRepostResponse{
		Success: true,
        Message: "Repost removed successfully",
	}
}

func (s *ThreadService) GetThreadByID(ctx context.Context, threadId string) *pb.Thread{
    var thread *model.Thread
    var err error

    thread, err = s.thread_repo.GetThreadByID(ctx, threadId)

    if err != nil {
        utils.Logger.Error("Failed to get thread", zap.Error(err))
        return &pb.Thread{};
    }
    var pbThread *pb.Thread
    poll, _ := s.poll_repo.ThreadHasPoll(ctx, thread.ID)

    if(poll != nil) {
        pollOptions, _ := s.pollVote_repo.GetPollVotesCount(poll.ID)

        if pollOptions == nil {
            var pollOptionsList []*pb.PollOption
            for _, option := range poll.Options {
                pollOptionsList = append(pollOptionsList, &pb.PollOption{
                    Option:    option,
                    VoteCount: 0,
                    Percentage: 0.0,
                })
            }
            pollOptions = pollOptionsList
        }

        poll := pb.Poll{
            Id:        poll.ID,
            PollOptions: poll.Options,
            PollExpireAt:  poll.ExpireAt.String(),
        }

        pbThread = &pb.Thread{
            Id:                    thread.ID,
            UserId:                thread.UserID,
            Content:               thread.Content,
            MediaUrls:             thread.MediaURLs,
            IsAdvertisement:       thread.IsAdvertisement,
            CreatedAt:             thread.CreatedAt.String(),
            ReplyPermission:       thread.ReplyPermission,
            PostedInCommunityId:   *thread.PostedInCommunityID,
            Pinned:                thread.Pinned,
            ThreadType:            "Poll",
            Poll:                  &poll,
            PollResult:            pollOptions,
            Categories:            thread.Categories,
        }
    }else{
        pbThread = &pb.Thread{
            Id:                    thread.ID,
            UserId:                thread.UserID,
            Content:               thread.Content,
            MediaUrls:             thread.MediaURLs,
            IsAdvertisement:       thread.IsAdvertisement,
            CreatedAt:             thread.CreatedAt.String(),
            ReplyPermission:       thread.ReplyPermission,
            PostedInCommunityId:   *thread.PostedInCommunityID,
            Pinned:                thread.Pinned,
            ThreadType:            "Non-Poll",
            Categories:            thread.Categories,
        }
    }

    return pbThread;
}

//Replies

func (s *ThreadService) CreateReply(ctx context.Context, req *pb.CreateReplyRequest) (*pb.CreateReplyResponse) {
    threadId := uuid.New().String()

    emptyStr := ""

    var scheduledPostAt *time.Time
    if req.ScheduledPostAt != "" {
        t, err := time.Parse(time.RFC3339, req.ScheduledPostAt)
        if err != nil {
            utils.Logger.Error("Failed to convert scheduled post time", zap.Error(err))
            return &pb.CreateReplyResponse{
                Success: false,
                Message: "Failed to convert scheduled post time",
            }
        }
        scheduledPostAt = &t
    }

    thread := &model.Thread{
        ID:                        threadId,
        UserID:                    req.UserId,
        Content:                   req.Content,
        MediaURLs:                 req.MediaUrls,
        ReplyPermission:           "everyone",
        PostedInCommunityID:       &emptyStr,
        IsAdvertisement:          false,
        ScheduledPostAt:          scheduledPostAt,
        Pinned:                   false,
    }

    if err := s.thread_repo.CreateThread(ctx, thread); err != nil {
        utils.Logger.Error("Failed to create thread (reply)", zap.Error(err))
        return &pb.CreateReplyResponse{
            Success: false,
            Message: "Failed to create thread (reply)",
        }
    }

    if(req.ThreadType == "poll"){
        poll_id := uuid.New().String()

        var expireAt time.Time
        if req.PollExpireAt != "" {
            t, err := time.Parse(time.RFC3339, req.PollExpireAt)
            if err != nil {
                utils.Logger.Error("Failed to convert poll expired time", zap.Error(err))
                return &pb.CreateReplyResponse{
                    Success: false,
                    Message: "Failed to convert poll expired time",
                }
            }
            expireAt = t
        }

        poll := &model.Poll{
            ID: poll_id,
            ThreadID: thread.ID,
            Options: req.PollOptions,
            ExpireAt: expireAt,
        }
        
        if err := s.poll_repo.CreatePoll(ctx, poll); err != nil {
            utils.Logger.Error("Failed to create poll", zap.Error(err))
            return &pb.CreateReplyResponse{
                Success: false,
                Message: "Failed to create poll",
            }
        }
    }

	reply := &model.Reply{
        ID: threadId,
		UserID:  req.UserId,
        ParentID: req.ParentId,
	}

	err := s.reply_repo.CreateReply(ctx, reply)
	if err != nil {
		utils.Logger.Error("Failed to create reply", zap.Error(err))
		return &pb.CreateReplyResponse{
			Success: false,
			Message: "Failed to create reply",
		}
	}

    
    utils.Logger.Info("Reply created successfully", zap.String("reply_id", reply.ID))
	return &pb.CreateReplyResponse{
		Success: true,
		Message: "Reply created successfully",
	}
}

func (s *ThreadService) GetReplyByUser(ctx context.Context, req *pb.GetReplyByUserRequest) (*pb.GetReplyByUserResponse) {
	replies, err := s.reply_repo.GetReplyByUser(ctx, req.UserId)
	if err != nil {
		utils.Logger.Error("Failed to get replies by user", zap.Error(err))
		return &pb.GetReplyByUserResponse{
			Success: false,
			Message: "Failed to retrieve replies by user",
		}
	}

    var threads []*pb.Thread
    for _, reply := range replies{
        thread := s.GetThreadByID(ctx, reply.ParentID)
        threads = append(threads, thread)
    }

    utils.Logger.Info("Replies by user retrieved successfully", zap.String("user_id", req.UserId))
	return &pb.GetReplyByUserResponse{
		Success: true,
        Message: "Replies by user retrieved successfully",
		Thread: threads,
	}
}

func (s *ThreadService) GetUserReply(ctx context.Context, req *pb.GetUserReplyRequest) (*pb.GetUserReplyResponse) {
	replies, err := s.reply_repo.GetReplyByUser(ctx, req.UserId)
	if err != nil {
		utils.Logger.Error("Failed to get replies by user", zap.Error(err))
		return &pb.GetUserReplyResponse{
			Success: false,
			Message: "Failed to retrieve replies by user",
		}
	}

    var threads []*pb.Thread
    for _, reply := range replies{
        thread := s.GetThreadByID(ctx, reply.ID)
        threads = append(threads, thread)
    }

    utils.Logger.Info("Replies by user retrieved successfully", zap.String("user_id", req.UserId))
	return &pb.GetUserReplyResponse{
		Success: true,
        Message: "Replies by user retrieved successfully",
		Thread: threads,
	}
}

func (s *ThreadService) GetReplyByParent(ctx context.Context, req *pb.GetReplyByParentRequest) (*pb.GetReplyByParentResponse) {
	replies, err := s.reply_repo.GetReplyByThread(ctx, req.ParentId)
	if err != nil {
		utils.Logger.Error("Failed to get replies for parent thread", zap.Error(err))
		return &pb.GetReplyByParentResponse{
			Success: false,
			Message: "Failed to retrieve replies for parent thread",
		}
	}

    var threads []*pb.Thread
    for _, reply := range replies{
        thread := s.GetThreadByID(ctx, reply.ID)
        threads = append(threads, thread)
    }

    utils.Logger.Info("Replies by parent thread retrieved successfully", zap.String("parent_id", req.ParentId))
    return &pb.GetReplyByParentResponse{
        Success: true,
        Message: "Replies by parent thread retrieved successfully",
        Thread: threads,
    }
}

func (s *ThreadService) GetReplyCountByThread(ctx context.Context, req *pb.GetReplyCountByThreadRequest) (*pb.GetReplyCountByThreadResponse) {
    replyCount, err := s.reply_repo.GetReplyCountByThread(ctx, req.ThreadId)
    
	if err != nil {
		utils.Logger.Error("Failed to get reply count by thread", zap.Error(err))
		return &pb.GetReplyCountByThreadResponse{
			Success: false,
			Message: "Failed to retrieve reply count by thread",
		}
	}

    utils.Logger.Info("Reply count retrieved successfully", zap.String("thread_id", req.ThreadId))
	return &pb.GetReplyCountByThreadResponse{
		Success: true,
        Message: "Reply count retrieved successfully",
        Comment: replyCount,
	}
}

//Votes

func (s *ThreadService) CheckVote(ctx context.Context, req *pb.CheckVoteRequest) (*pb.CheckVoteResponse) {
    check, _ := s.pollVote_repo.CheckVoteUser(ctx, req.UserId, req.PollId)
    
	if !check {
		utils.Logger.Error("Failed to retrieve user vote", zap.String("poll_id", req.PollId))
		return &pb.CheckVoteResponse{
			Success: false,
			Message: "Failed to retrieve user vote",
		}
	}

    utils.Logger.Info("User Vote retrieved successfully", zap.String("poll_id", req.PollId))
	return &pb.CheckVoteResponse{
		Success: true,
        Message: "User Vote retrieved successfully",
	}
}

func (s *ThreadService) Vote(ctx context.Context, req *pb.VoteRequest) (*pb.VoteResponse) {
    poll := &model.PollVote{
        ID: uuid.New().String(),
        PollID: req.PollId,
        UserID: req.UserId,
        SelectedOption: req.Option,
	}

	err := s.pollVote_repo.CreateVote(ctx, poll)
	if err != nil {
		utils.Logger.Error("Failed to create vote", zap.Error(err))
		return &pb.VoteResponse{
			Success: false,
			Message: "Failed to vote",
		}
	}

    
    utils.Logger.Info("Vote created successfully", zap.String("poll_id", req.PollId))
	return &pb.VoteResponse{
		Success: true,
		Message: "Vote created successfully",
	}
}

func (s *ThreadService) GetThreadCategories(ctx context.Context) (*pb.GetThreadCategoriesResponse, error) {
	categories, err := s.category_repo.GetAllCategories(ctx)
	if err != nil {
		utils.Logger.Error("Failed to get community categories: ", zap.Error(err))
		return &pb.GetThreadCategoriesResponse{
			Success: false,
			Message: "Failed to get community categories",
		}, nil
	}

	var titles []string
	for _, category := range categories {
		titles = append(titles, category.Title)
	}

	return &pb.GetThreadCategoriesResponse{
		Success:    true,
		Message:    "Community categories retrieved successfully",
		Categories: titles,
	}, nil
}

func (s *ThreadService) UpdateThreadCategory(ctx context.Context, req *pb.UpdateThreadCategoryRequest) (*pb.BaseResponseThread, error) {
	err := s.category_repo.UpdateCategoryTitle(ctx, req.OldCategory, req.NewCategory)
	if err != nil {
		utils.Logger.Error("Failed to update community category: ", zap.Error(err))
		return &pb.BaseResponseThread{
			Success: false,
			Message: "Failed to update community category",
		}, nil
	}

	return &pb.BaseResponseThread{
		Success: true,
		Message: "Community category updated successfully",
	}, nil
}

func (s *ThreadService) DeleteThreadCategory(ctx context.Context, req *pb.DeleteThreadCategoryRequest) (*pb.BaseResponseThread, error) {
	err := s.category_repo.DeleteCategory(ctx, req.Category)
	if err != nil {
		utils.Logger.Error("Failed to delete community category: ", zap.Error(err))
		return &pb.BaseResponseThread{
			Success: false,
			Message: "Failed to delete community category",
		}, nil
	}

	return &pb.BaseResponseThread{
		Success: true,
		Message: "Community category deleted successfully",
	}, nil
}

func (s *ThreadService) CreateThreadCategory(ctx context.Context, req *pb.CreateThreadCategoryRequest) (*pb.BaseResponseThread, error) {
	category := &model.Category{
		Title: req.Category,
	}

	err := s.category_repo.CreateCategory(ctx, category)
	if err != nil {
		utils.Logger.Error("Failed to create community category: ", zap.Error(err))
		return &pb.BaseResponseThread{
			Success: false,
			Message: "Failed to create community category",
		}, nil
	}

	return &pb.BaseResponseThread{
		Success: true,
		Message: "Community category created successfully",
	}, nil
}