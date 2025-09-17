package repository

import (
	"context"

	"github.com/Acad600-TPA/WEB-DO-242/backend/thread-service/internal/model"
	"github.com/Acad600-TPA/WEB-DO-242/backend/thread-service/internal/utils"
	pb "github.com/Acad600-TPA/WEB-DO-242/backend/thread-service/proto"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type PollVoteRepository struct {
    db *gorm.DB
}

func NewPollVoteRepository(db *gorm.DB) *PollVoteRepository {
    return &PollVoteRepository{db: db}
}

func (r *PollVoteRepository) CreateVote(ctx context.Context, vote *model.PollVote) error {
	return r.db.WithContext(ctx).Create(&vote).Error
}

func (r *PollVoteRepository) CheckVoteUser(ctx context.Context, userID string, pollID string) (bool, error) {
	var poll *model.PollVote
	err := r.db.WithContext(ctx).Where("user_id = ? AND poll_id = ?", userID, pollID).First(&poll).Error
	if err != nil {
		utils.Logger.Error("Error retrieving repost for user and thread", zap.Error(err))
		return false, err
	}
    if(poll == nil) {
        return false, nil
    }
	return true, nil
}

func (r *PollVoteRepository) GetPollVotesCount(pollId string) ([]*pb.PollOption, error) {
    var results []struct {
        SelectedOption string
        VoteCount      int64
    }

    err := r.db.Table("poll_votes").
        Select("selected_option, COUNT(*) as vote_count").
        Where("poll_id = ?", pollId).
        Group("selected_option").
        Scan(&results).Error

    if err != nil {
        if err == gorm.ErrRecordNotFound {
            // If no record is found, return nil (no poll for the thread)
            utils.Logger.Info("No poll found for thread", zap.String("poll_id", pollId))
            return nil, nil
        }
        return nil, err
    }

    var totalVotes int64
    err = r.db.Table("poll_votes").
        Where("poll_id = ?", pollId).
        Count(&totalVotes).Error

    if err != nil {
        return nil, err
    }

    var pollOptions []*pb.PollOption
    for _, result := range results {
        percentage := float64(result.VoteCount) / float64(totalVotes) * 100
        pollOptions = append(pollOptions, &pb.PollOption{
            Option:    result.SelectedOption,
            VoteCount: int32(result.VoteCount),
            Percentage: percentage,
        })
    }

    return pollOptions, nil
}
