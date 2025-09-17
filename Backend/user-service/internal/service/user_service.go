package service

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/Acad600-TPA/WEB-DO-242/backend/user-service/internal/cache"
	"github.com/Acad600-TPA/WEB-DO-242/backend/user-service/internal/model"
	"github.com/Acad600-TPA/WEB-DO-242/backend/user-service/internal/repository"
	"github.com/Acad600-TPA/WEB-DO-242/backend/user-service/internal/utils"
	pb "github.com/Acad600-TPA/WEB-DO-242/backend/user-service/proto"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"github.com/streadway/amqp"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
    block_repo *repository.BlockRepository
    follow_repo  *repository.FollowRepository
    user_repo  *repository.UserRepository
    cache *redis.Client
    rabbitMQChannel *amqp.Channel
}

func NewUserService(block_repo *repository.BlockRepository, follow_repo *repository.FollowRepository, user_repo *repository.UserRepository, cache *redis.Client, rabbitMQChannel *amqp.Channel,) *UserService {
    return &UserService{
        block_repo: block_repo,
        follow_repo: follow_repo,
        user_repo:  user_repo,
        cache: cache,
        rabbitMQChannel: rabbitMQChannel,
    }
}

func generateVerificationCode() string {
	rand.Seed(time.Now().UnixNano())
	return fmt.Sprintf("%06d", rand.Intn(1000000))
}

func (s *UserService) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse) {
    var user *model.User
    var err error

    user, err = s.user_repo.GetUserByEmail(ctx, strings.ToLower(req.Email))
    if err != nil {
        utils.Logger.Error("Account not found", zap.Error(err))
        return &pb.LoginResponse{
            Success: false,
            Message: "Account not found",
        }
    }

    if(user.IsBanned || !user.IsActive){
        utils.Logger.Info("Account has been banned or inactive", zap.Error(err))
        return &pb.LoginResponse{
            Success: false,
            Message: "Account has been banned or inactive",
        }
    }

    if ((user.Password == nil || *user.Password == "") && req.GoogleId == "") {
        utils.Logger.Error("Account signed up using google", zap.Error(err))
        return &pb.LoginResponse{
            Success: false,
            Message: "Account signed up using google",
        }
    }

    if req.GoogleId == ""{
        err = bcrypt.CompareHashAndPassword([]byte(*user.Password), []byte(req.Password))
        if err != nil {
            utils.Logger.Error("Incorrect password", zap.Error(err))
            return &pb.LoginResponse{
                Success: false,
                Message: "Incorrect password",
            }
        }
    }

    accessToken, err := utils.GenerateJWT(user, "access")
    if err != nil {
        utils.Logger.Error("Failed to generate access token", zap.Error(err))
        return &pb.LoginResponse{
                Success: false,
                Message: "Failed to generate access token",
        }
    }

    refreshToken, err := utils.GenerateJWT(user, "refresh")
    if err != nil {
        utils.Logger.Error("Failed to generate refresh token", zap.Error(err))
        return &pb.LoginResponse{
                Success: false,
                Message: "Failed to generate refresh token",
        }
    }

    utils.Logger.Info("Login Success", zap.String("email", strings.ToLower(req.Email))) 
    return &pb.LoginResponse{
        Success: true,
        Message: "Login Success",
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
    }
}

func (s *UserService) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse) {
    existingUsername, err := s.user_repo.GetUserByUsername(ctx, strings.ToLower(req.Username))

    if existingUsername != nil {
        utils.Logger.Error("Username already exist in the database", zap.Error(err))
        return &pb.RegisterResponse{
            Success: false,
            Message: "User already exists with this username",
        }
    }

    existingUser, err := s.user_repo.GetUserByEmail(ctx, strings.ToLower(req.Email))

    if existingUser != nil {
        utils.Logger.Error("Email already exist in the database", zap.Error(err))
        return &pb.RegisterResponse{
            Success: false,
            Message: "User already exists with this email",
        }
    }

    hashedPassword := []byte{}
    if req.Password != ""{
        hashedPassword, err = bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
        if err != nil {
            utils.Logger.Error("Failed to encrypt the password", zap.Error(err))
            return &pb.RegisterResponse{
                Success: false,
                Message: "Failed to hash password",
            }
        }
    }

	dob, err := time.Parse("2006-01-02", req.DateOfBirth)

    user := &model.User{
        ID:               uuid.New().String(),
        Name:             req.Name,
        Username:         strings.ToLower(req.Username),
        Email:            strings.ToLower(req.Email),
        Gender:           req.Gender,
        ProfilePicture:   req.ProfilePicture,
        Banner:           req.Banner,
        DateOfBirth:      dob,
        SecurityQuestion: req.SecurityQuestion,
        SecurityAnswer:   strings.ToLower(req.SecurityAnswer),
        IsVerified:       false,
    }
    fmt.Println("UserId", user.ID)
    utils.Logger.Info("User", zap.Any("user", user))

    if req.Password != "" {
        hashedPasswordStr := string(hashedPassword)
        user.Password = &hashedPasswordStr
    }

    err = cache.SavePendingUser(ctx, s.cache, strings.ToLower(req.Email), user)
    if err != nil {
        utils.Logger.Error("Failed to save pending user", zap.Error(err))
        return &pb.RegisterResponse{
            Success: false,
            Message: "Failed to save pending user",
        }
    }

    code := generateVerificationCode()

    err = utils.SendVerificationEmail(s.rabbitMQChannel, strings.ToLower(req.Email), code)
    if err != nil {
        utils.Logger.Error("Failed to send verification email", zap.Error(err))
        return &pb.RegisterResponse{
            Success: false,
            Message: "Failed to send verification email",
        }
    }

    err = cache.SaveVerificationCode(ctx, s.cache, strings.ToLower(req.Email), code)
    if err != nil {
        utils.Logger.Error("Failed to save verification code in redis cache", zap.Error(err))
        return &pb.RegisterResponse{
            Success: false,
            Message: "Failed to save verification code",
        }
    }

    utils.Logger.Info("Verification email sent", zap.String("email", strings.ToLower(req.Email)))

    return &pb.RegisterResponse{Success: true, Message: "Continue to verify the email"}
}

func (s *UserService) EditProfile(ctx context.Context, req *pb.EditProfileRequest) (*pb.EditProfileResponse) {
    existingUsername, err := s.user_repo.GetUserByUsername(ctx, strings.ToLower(req.Username))

    if existingUsername != nil && existingUsername.ID != req.UserId {
        utils.Logger.Error("Username already exist in the database", zap.Error(err))
        return &pb.EditProfileResponse{
            Success: false,
            Message: "User already exists with this username",
        }
    }

    existingUser, err := s.user_repo.GetUserByEmail(ctx, strings.ToLower(req.Email))

    if existingUser != nil && existingUser.ID != req.UserId {
        utils.Logger.Error("Email already exist in the database", zap.Error(err))
        return &pb.EditProfileResponse{
            Success: false,
            Message: "User already exists with this email",
        }
    }

    hashedPassword := []byte{}
    if(req.OldPassword != "" && req.NewPassword != ""){
        if(*existingUser.Password != "" && existingUser.Password != nil){
            err = bcrypt.CompareHashAndPassword([]byte(*existingUser.Password), []byte(req.NewPassword))
            if err != nil {
                utils.Logger.Error("Incorrect password", zap.Error(err))
                return &pb.EditProfileResponse{
                    Success: false,
                    Message: "Incorrect old password",
                }
            }
        }

        hashedPassword, err = bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
        if err != nil {
            utils.Logger.Error("Failed to encrypt the password", zap.Error(err))
            return &pb.EditProfileResponse{
                Success: false,
                Message: "Failed to hash password",
            }
        }
    }

	dob, err := time.Parse("2006-01-02", req.DateOfBirth)

    var profilePicture string = req.ProfilePicture
    if(profilePicture == ""){
        profilePicture = existingUser.ProfilePicture
    }
    var bannerPicture string = req.Banner
    if(bannerPicture == ""){
        bannerPicture = existingUser.Banner
    }

    user := &model.User{
        ID:               req.UserId,
        Name:             req.Name,
        Username:         strings.ToLower(req.Username),
        Bio:              req.Bio,
        Email:            strings.ToLower(req.Email),
        Gender:           req.Gender,
        DateOfBirth:      dob,
        SecurityQuestion: req.SecurityQuestion,
        SecurityAnswer:   strings.ToLower(req.SecurityAnswer),
        ProfilePicture:   profilePicture,
        Banner:           bannerPicture,
    }

    if(req.NewPassword != "" && req.OldPassword != "") {
        hashedPasswordStr := string(hashedPassword)
        user.Password = &hashedPasswordStr
    }

    err = s.user_repo.EditProfile(ctx, user)
    if err != nil {
        utils.Logger.Error("Failed to edit profile", zap.Error(err))
        return &pb.EditProfileResponse{
            Success: false,
            Message: "Failed to edit profile",
        }
    }

    utils.Logger.Info("Profiled edited", zap.String("user_id", strings.ToLower(req.UserId)))

    return &pb.EditProfileResponse{Success: true, Message: "Profiled edited"}
}

func (s *UserService) ResendCode(ctx context.Context, req *pb.ResendCodeRequest) (*pb.ResendCodeResponse) {
    var err error

    cache.DeleteVerificationCode(ctx, s.cache, strings.ToLower(req.Email))
    code := generateVerificationCode()
    err = utils.SendVerificationEmail(s.rabbitMQChannel, strings.ToLower(req.Email), code)
    if err != nil {
        utils.Logger.Error("Failed to send verification email", zap.Error(err))
        return &pb.ResendCodeResponse{
            Success: false,
            Message: "Failed to send verification email",
        }
    }

    err = cache.SaveVerificationCode(ctx, s.cache, strings.ToLower(req.Email), code)
    if err != nil {
        utils.Logger.Error("Failed to save verification code in redis cache", zap.Error(err))
        return &pb.ResendCodeResponse{
            Success: false,
            Message: "Failed to save verification code",
        }
    }

    utils.Logger.Info("Verification email resent", zap.String("email", strings.ToLower(req.Email)))
    return &pb.ResendCodeResponse{
        Success: true,
        Message: "Successfully to resent verification code",
    }
}

func (s *UserService) VerifyEmail(ctx context.Context, req *pb.VerifyEmailRequest) (*pb.VerifyEmailResponse) {
    code, err := cache.GetVerificationCode(ctx, s.cache, strings.ToLower(req.Email))

    if err != nil {
        utils.Logger.Error("Verification code not found", zap.Error(err))
        return &pb.VerifyEmailResponse{
            Success: false,
            Message: "Verification code not found",
        }
    }

    if code != req.VerificationCode {
        utils.Logger.Error("Invalid verification code", zap.Error(err))
        return &pb.VerifyEmailResponse{
            Success: false,
            Message: "Invalid verification code",
        }
    }

    user, err := cache.GetPendingUser(ctx, s.cache, strings.ToLower(req.Email))
    if err != nil {
        utils.Logger.Error("Pending user not found", zap.Error(err))
        return &pb.VerifyEmailResponse{
            Success: false,
            Message: "Pending user not found",
        }
    }

    if err := s.user_repo.CreateUser(ctx, user); err != nil {
        utils.Logger.Error("Failed to create user", zap.Error(err))
        return &pb.VerifyEmailResponse{
            Success: false,
            Message: "Failed to create user",
        }
    }
    
    utils.SendRegistrationEmail(user.Email, user.Username)

    cache.DeletePendingUser(ctx, s.cache, strings.ToLower(req.Email))
    cache.DeleteVerificationCode(ctx, s.cache, strings.ToLower(req.Email))
    utils.Logger.Info("User verified, account created successfully", zap.String("email", strings.ToLower(req.Email))) 
    return &pb.VerifyEmailResponse{Success: true, Message: "User verified, account created successfully"}
}

func (s *UserService) GetQuestion(ctx context.Context, req *pb.GetQuestionRequest) (*pb.GetQuestionResponse) {
    user, err  := s.user_repo.GetUserByEmail(ctx, strings.ToLower(req.Email));

    if err != nil {
        utils.Logger.Error("User not exist in the database", zap.Error(err))
        return &pb.GetQuestionResponse{
            Success: false,
            Message: "User not found",
        }
    }

    utils.Logger.Info("Sucessfully retrieved security question", zap.String("email", strings.ToLower(req.Email))) 
    return &pb.GetQuestionResponse{
        Success: true,
        Message: "Sucessfully retrieved security question",
        Question: user.SecurityQuestion,
    }
}

func (s *UserService) ResetPassword(ctx context.Context, req *pb.ResetPasswordRequest) (*pb.ResetPasswordResponse) {
    user, err  := s.user_repo.GetUserByEmail(ctx, strings.ToLower(req.Email));

    if(user.IsBanned){
        utils.Logger.Error("User is banned", zap.Error(err))
        return &pb.ResetPasswordResponse{
            Success: false,
            Message: "User is banned",
        }
    }

    if err != nil {
        utils.Logger.Error("User not found", zap.Error(err))
        return &pb.ResetPasswordResponse{
            Success: false,
            Message: "User not found",
        }
    }

    if(user.IsBanned){
        utils.Logger.Info("User is banned", zap.String("email", strings.ToLower(req.Email)))
        return &pb.ResetPasswordResponse{
            Success: false,
            Message: "User is banned",
        }
    }

    if(!user.IsActive){
        utils.Logger.Info("User is inactive", zap.String("email", strings.ToLower(req.Email)))
        return &pb.ResetPasswordResponse{
            Success: false,
            Message: "User is inactive",
        }
    }
    
    if strings.ToLower(req.Answer) != user.SecurityAnswer{
        utils.Logger.Error("Security answer incorrect", zap.Error(err))
        return &pb.ResetPasswordResponse{
            Success: false,
            Message: "Security answer incorrect",
        }
    }

    if user.Password != nil{
        err = bcrypt.CompareHashAndPassword([]byte(*user.Password), []byte(req.Password))
        if err == nil {
            utils.Logger.Error("New password can't be the same as the old one", zap.Error(err))
            return &pb.ResetPasswordResponse{
                Success: false,
                Message: "New password can't be the same as the old one",
            }
        }
    }

    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
    if err != nil {
        utils.Logger.Error("Failed to hash password", zap.Error(err))
        return &pb.ResetPasswordResponse{
            Success: false,
            Message: "Failed to hash password",
        }
    }

    hashedPasswordStr := string(hashedPassword)
    s.user_repo.ChangePassword(ctx, strings.ToLower(req.Email), &hashedPasswordStr);

    utils.Logger.Info("Password reset successfully", zap.String("email", strings.ToLower(req.Email))) 
    return &pb.ResetPasswordResponse{
        Success: true,
        Message: "Password reset successfully",
    }
}

func (s *UserService) CheckUserByEmail(ctx context.Context, req *pb.GetUserByEmailRequest) (*pb.GetUserByEmailResponse) {
    user, _  := s.user_repo.GetUserByEmail(ctx, strings.ToLower(req.Email));

    if user == nil {
        utils.Logger.Info("User not exist in the database", zap.String("email", strings.ToLower(req.Email)))
        return &pb.GetUserByEmailResponse{
            Success: true,
            Message: "User not found",
        }
    }

    utils.Logger.Info("Sucessfully retrieved user", zap.String("email", strings.ToLower(req.Email))) 
    return &pb.GetUserByEmailResponse{
        Success: true,
        Message: "Sucessfully retrieved user",
    }
}

func (s *UserService) GetUserById(ctx context.Context, req *pb.GetUserByIdRequest) (*pb.GetUserByIdResponse) {
    user, _  := s.user_repo.GetUserByID(ctx, req.Id);

    if user == nil {
        utils.Logger.Info("User not exist in the database", zap.String("id", req.Id))
        return &pb.GetUserByIdResponse{
            Success: true,
            Message: "User not found",
        }
    }
    
    pbUser := &pb.User{
        Id: user.ID,
        Name: user.Name,
        Username: user.Username,
        Email: user.Email,
        Gender: user.Gender,
        ProfilePicture: user.ProfilePicture,
        Banner: user.Banner,
        DateOfBirth: user.DateOfBirth.Format("2006-01-02"),
        IsVerified: user.IsVerified,
        IsActive: user.IsActive,
        IsBanned: user.IsBanned,
        IsPrivate: user.IsPrivate,
        Bio: user.Bio,
        CreatedAt: user.CreatedAt.Format("2006-01-02 15:04:05"),
        IsSubscribe: user.IsSubscribe,
        IsAdmin: user.IsAdmin,
    }

    utils.Logger.Info("Sucessfully retrieved user", zap.String("id", req.Id)) 
    return &pb.GetUserByIdResponse{
        Success: true,
        Message: "Sucessfully retrieved user",
        User: pbUser,
    }
}

func (s *UserService) GetAllUser(ctx context.Context) (*pb.GetAllUserResponse) {
    users, _  := s.user_repo.GetAllUser(ctx);

    if users == nil {
        utils.Logger.Info("Users not exist in the database")
        return &pb.GetAllUserResponse{
            Success: true,
            Message: "Users not found",
        }
    }
    
    var pbUsers []*pb.User
    for _, user := range users {
        pbUser := &pb.User{
            Id:             user.ID,
            Name:           user.Name,
            Username:       user.Username,
            Email:          user.Email,
            Gender:         user.Gender,
            ProfilePicture: user.ProfilePicture,
            Banner:         user.Banner,
            DateOfBirth:    user.DateOfBirth.Format("2006-01-02"),
            IsVerified:     user.IsVerified,
            IsActive:       user.IsActive,
            IsBanned:       user.IsBanned,
            IsPrivate:      user.IsPrivate,
            Bio:            user.Bio,
            CreatedAt:      user.CreatedAt.Format("2006-01-02 15:04:05"),
            IsSubscribe:    user.IsSubscribe,
            IsAdmin: user.IsAdmin,
        }
        pbUsers = append(pbUsers, pbUser)
    }

    utils.Logger.Info("Sucessfully retrieved users") 
    return &pb.GetAllUserResponse{
        Success: true,
        Message: "Sucessfully retrieved user",
        Users: pbUsers,
    }
}


func (s *UserService) GetUserByUsername(ctx context.Context, req *pb.GetUserByUsernameRequest) (*pb.GetUserByUsernameResponse) {
    user, _  := s.user_repo.GetUserByUsername(ctx, req.Username);

    if user == nil {
        utils.Logger.Info("User not exist in the database", zap.String("username", req.Username))
        return &pb.GetUserByUsernameResponse{
            Success: true,
            Message: "User not found",
        }
    }
    
    pbUser := &pb.User{
        Id: user.ID,
        Name: user.Name,
        Username: user.Username,
        Email: user.Email,
        Gender: user.Gender,
        ProfilePicture: user.ProfilePicture,
        Banner: user.Banner,
        DateOfBirth: user.DateOfBirth.Format("2006-01-02"),
        IsVerified: user.IsVerified,
        IsActive: user.IsActive,
        IsBanned: user.IsBanned,
        IsPrivate: user.IsPrivate,
        Bio: user.Bio,
        CreatedAt: user.CreatedAt.Format("2006-01-02 15:04:05"),
        IsSubscribe: user.IsSubscribe,
        IsAdmin: user.IsAdmin,
    }

    utils.Logger.Info("Sucessfully retrieved user", zap.String("username", req.Username)) 
    return &pb.GetUserByUsernameResponse{
        Success: true,
        Message: "Sucessfully retrieved user",
        User: pbUser,
    }
}

func (s *UserService) DecodeJWT(ctx context.Context, req *pb.DecodeJWTRequest) (*pb.DecodeJWTResponse) {
    claims, err := utils.DecodeJWT(req.AccessToken)

    if err != nil {
        utils.Logger.Error("Failed to decode JWT", zap.Error(err))
        if err.Error() == "token expired" {
            return &pb.DecodeJWTResponse{
                Success: false,
                Message: "Token has expired",
            }
        }
    }

    user, _  := s.user_repo.GetUserByID(ctx, claims.Subject);

    if user == nil {
        utils.Logger.Info("User not exist in the database", zap.String("id", claims.Subject))
        return &pb.DecodeJWTResponse{
            Success: false,
            Message: "User not found",
        }
    }
    
    pbUser := &pb.User{
        Id: user.ID,
        Name: user.Name,
        Username: user.Username,
        Email: user.Email,
        Gender: user.Gender,
        ProfilePicture: user.ProfilePicture,
        Banner: user.Banner,
        DateOfBirth: user.DateOfBirth.Format("2006-01-02"),
        IsVerified: user.IsVerified,
        IsActive: user.IsActive,
        IsBanned: user.IsBanned,
        IsPrivate: user.IsPrivate,
        Bio: user.Bio,
        CreatedAt: user.CreatedAt.Format("2006-01-02 15:04:05"),
        IsSubscribe: user.IsSubscribe,
        IsAdmin: user.IsAdmin,
    }

    utils.Logger.Info("Sucessfully retrieved user", zap.String("id", claims.Subject)) 
    return &pb.DecodeJWTResponse{
        Success: true,
        Message: "Sucessfully retrieved user",
        User: pbUser,
    }
}

func (s *UserService) RefreshJWT(ctx context.Context, req *pb.RefreshJWTRequest) (*pb.RefreshJWTResponse) {
    accessToken, err := utils.GenerateAccessTokenFromRefreshToken(req.RefreshToken)

    if err != nil {
        utils.Logger.Error("Failed to generate access token", zap.Error(err))
        return &pb.RefreshJWTResponse{
            Success: false,
            Message: "Failed to generate access token",
        }
    }

    utils.Logger.Info("Sucessfully generate access token") 
    return &pb.RefreshJWTResponse{
        Success: true,
        Message: "Sucessfully retrieved user",
        AccessToken: accessToken,
    }
}

func (s *UserService) Deactivate(ctx context.Context, req *pb.DeactivateRequest) (*pb.DeactivateResponse) {
    err  := s.user_repo.DeactivateUser(ctx, req.UserId);

    if err != nil {
        utils.Logger.Info("Fail deactivate user", zap.String("user_id", req.UserId))
        utils.Logger.Error("Failed to deactivate user", zap.Error(err))
        return &pb.DeactivateResponse{
            Success: false,
            Message: "Fail deactivate user",
        }
    }

    utils.Logger.Info("Sucessfully deactivate user") 
    return &pb.DeactivateResponse{
        Success: true,
        Message: "Sucessfully deactivate user",
    }
}

func (s *UserService) SetPrivate(ctx context.Context, req *pb.SetPrivateRequest) (*pb.SetPrivateResponse) {
    err  := s.user_repo.SetPrivate(ctx, req.UserId, req.Private);

    if err != nil {
        utils.Logger.Info("Fail change private user", zap.String("user_id", req.UserId))
        return &pb.SetPrivateResponse{
            Success: false,
            Message: "Fail change private user",
        }
    }

    utils.Logger.Info("Sucessfully change private user") 
    return &pb.SetPrivateResponse{
        Success: true,
        Message: "Sucessfully change private user",
    }
}

func (s *UserService) BanUser(ctx context.Context, req *pb.BanRequest) (*pb.BanResponse) {
    err  := s.user_repo.BanUser(ctx, req.Id);

    if err != nil {
        utils.Logger.Info("Fail to ban user", zap.String("user_id", req.Id))
        return &pb.BanResponse{
            Success: false,
            Message: "Fail to ban user",
        }
    }

    utils.Logger.Info("Sucessfully ban user") 
    return &pb.BanResponse{
        Success: true,
        Message: "Sucessfully ban user",
    }
}


func (s *UserService) UnbanUser(ctx context.Context, req *pb.UnbanRequest) (*pb.UnbanResponse) {
    err  := s.user_repo.UnbanUser(ctx, req.Id);

    if err != nil {
        utils.Logger.Info("Failed to unban user", zap.String("user_id", req.Id))
        return &pb.UnbanResponse{
            Success: false,
            Message: "Failed to unban user",
        }
    }

    utils.Logger.Info("Sucessfully unban user") 
    return &pb.UnbanResponse{
        Success: true,
        Message: "Sucessfully unban user",
    }
}

//Follow
func (s *UserService) Follow(ctx context.Context, req *pb.FollowRequest) (*pb.FollowResponse) {
    follow := &model.Follow{
        FollowerID: req.FollowerId,
        FollowedID: req.FollowedId,
    }
    err  := s.follow_repo.CreateFollow(ctx, follow);

    if err != nil {
        utils.Logger.Info("Fail follow user", zap.String("follower_id", req.FollowerId), zap.String("followed_id", req.FollowedId))
        return &pb.FollowResponse{
            Success: false,
            Message: "Fail follow user",
        }
    }

    utils.Logger.Info("Sucessfully follow user") 
    return &pb.FollowResponse{
        Success: true,
        Message: "Sucessfully follow user",
    }
}

func (s *UserService) Unfollow(ctx context.Context, req *pb.UnfollowRequest) (*pb.UnfollowResponse) {
    err  := s.follow_repo.DeleteFollow(ctx, req.FollowerId, req.FollowedId);

    if err != nil {
        utils.Logger.Info("Fail unfollow user", zap.String("follower_id", req.FollowerId), zap.String("followed_id", req.FollowedId))
        return &pb.UnfollowResponse{
            Success: false,
            Message: "Fail unfollow user",
        }
    }

    utils.Logger.Info("Sucessfully follow user") 
    return &pb.UnfollowResponse{
        Success: true,
        Message: "Sucessfully unfollow user",
    }
}

func (s *UserService) CountFollowers(ctx context.Context, req *pb.CountFollowersRequest) (*pb.CountFollowersResponse) {
    follower, err  := s.follow_repo.CountFollowers(ctx, req.UserId);

    if err != nil {
        utils.Logger.Info("Fail count followers", zap.String("user_id", req.UserId))
        return &pb.CountFollowersResponse{
            Success: false,
            Message: "Fail count followers",
        }
    }

    utils.Logger.Info("Sucessfully count followers") 
    return &pb.CountFollowersResponse{
        Success: true,
        Message: "Sucessfully count followers",
        Follower: follower,
    }
}

func (s *UserService) CountFollowing(ctx context.Context, req *pb.CountFollowingRequest) (*pb.CountFollowingResponse) {
    following, err  := s.follow_repo.CountFollowing(ctx, req.UserId);

    if err != nil {
        utils.Logger.Info("Fail count following", zap.String("user_id", req.UserId))
        return &pb.CountFollowingResponse{
            Success: false,
            Message: "Fail count following",
        }
    }

    utils.Logger.Info("Sucessfully count following") 
    return &pb.CountFollowingResponse{
        Success: true,
        Message: "Sucessfully count following",
        Following: following,
    }
}

func (s *UserService) CheckFollow(ctx context.Context, req *pb.CheckFollowRequest) (*pb.CheckFollowResponse) {
    follow, _  := s.follow_repo.GetFollow(ctx, req.FollowerId, req.FollowedId);

    if(follow != nil){
        utils.Logger.Info("Following User") 
        return &pb.CheckFollowResponse{
            Success: true,
            Message: "Following User",
        }
    }else{
        utils.Logger.Info("Not Following User") 
        return &pb.CheckFollowResponse{
            Success: false,
            Message: "Not Following User",
        }
    }
}

func (s *UserService) GetFollowing(ctx context.Context, req *pb.CheckFollowRequest) (*pb.CheckFollowResponse) {
    follow, _  := s.follow_repo.GetFollow(ctx, req.FollowerId, req.FollowedId);

    if(follow != nil){
        utils.Logger.Info("Following User") 
        return &pb.CheckFollowResponse{
            Success: true,
            Message: "Following User",
        }
    }else{
        utils.Logger.Info("Not Following User") 
        return &pb.CheckFollowResponse{
            Success: false,
            Message: "Not Following User",
        }
    }
}

func (s *UserService) CheckFollower(ctx context.Context, req *pb.CheckFollowerRequest) (*pb.CheckFollowerResponse) {
    follow, _  := s.follow_repo.CheckFollower(ctx, req.UserId, req.FollowerId);

    if(follow == true){
        utils.Logger.Info("Follower") 
        return &pb.CheckFollowerResponse{
            Success: true,
            Message: "Follower",
        }
    }else{
        utils.Logger.Info("Not Follower") 
        return &pb.CheckFollowerResponse{
            Success: false,
            Message: "Not Follower",
        }
    }
}

func (s *UserService) GetFriends(ctx context.Context, req *pb.GetFriendsRequest) (*pb.GetFriendsResponse) {
    followData, err  := s.follow_repo.GetFriends(ctx, req.UserId);

    if err != nil {
        utils.Logger.Info("Fail getting follow data", zap.String("user_id", req.UserId))
        return &pb.GetFriendsResponse{
            Success: false,
            Message: "Fail getting follow data",
        }
    }

    var friends []*model.User
	for _, follow := range followData {
		user, err := s.user_repo.GetUserByID(ctx, follow.FollowedID)
		if err != nil {
			utils.Logger.Info("Fail getting friend data", zap.String("user_id", req.UserId))
            return &pb.GetFriendsResponse{
                Success: false,
                Message: "Fail getting friend data",
            }
		}
		friends = append(friends, user)
	}

    if(friends == nil){
        utils.Logger.Info("No friends found", zap.String("user_id", req.UserId))
        return &pb.GetFriendsResponse{
            Success: false,
            Message: "No friends found",
        }
    }

    friendsPb := []*pb.User{}
    for _, user := range friends {
        pbUser := &pb.User{
            Id: user.ID,
            Name: user.Name,
            Username: user.Username,
            Email: user.Email,
            Gender: user.Gender,
            ProfilePicture: user.ProfilePicture,
            Banner: user.Banner,
            DateOfBirth: user.DateOfBirth.Format("2006-01-02"),
            IsVerified: user.IsVerified,
            IsActive: user.IsActive,
            IsBanned: user.IsBanned,
            IsPrivate: user.IsPrivate,
            Bio: user.Bio,
            CreatedAt: user.CreatedAt.Format("2006-01-02 15:04:05"),
            IsSubscribe: user.IsSubscribe,
            IsAdmin: user.IsAdmin,
        }
        friendsPb = append(friendsPb, pbUser)
    }

    utils.Logger.Info("Sucessfully retrieved friends", zap.String("user_id", req.UserId)) 
    return &pb.GetFriendsResponse{
        Success: true,
        Message: "Sucessfully retrieved friends",
        Friends: friendsPb,
    }
}

//Block
func (s *UserService) Block(ctx context.Context, req *pb.BlockRequest) (*pb.BlockResponse) {
    block := &model.Block{
        BlockerId: req.UserId,
        BlockedId: req.BlockedId,
    }
    err  := s.block_repo.CreateBlock(ctx, block);

    if err != nil {
        utils.Logger.Info("Fail block user", zap.String("blocker_id", req.UserId), zap.String("blocked_id", req.BlockedId))
        return &pb.BlockResponse{
            Success: false,
            Message: "Fail block user",
        }
    }

    utils.Logger.Info("Sucessfully block user") 
    return &pb.BlockResponse{
        Success: true,
        Message: "Sucessfully block user",
    }
}

func (s *UserService) Unblock(ctx context.Context, req *pb.UnblockRequest) (*pb.UnblockResponse) {
    err  := s.block_repo.DeleteBlock(ctx, req.UserId, req.BlockedId);

    if err != nil {
        utils.Logger.Info("Fail unblock user", zap.String("blocker_id", req.UserId), zap.String("blocked_id", req.BlockedId))
        return &pb.UnblockResponse{
            Success: false,
            Message: "Fail unblock user",
        }
    }

    utils.Logger.Info("Sucessfully unblock user") 
    return &pb.UnblockResponse{
        Success: true,
        Message: "Sucessfully unblock user",
    }
}

func (s *UserService) GetBlock(ctx context.Context, req *pb.GetBlockRequest) (*pb.GetBlockResponse) {
    blocks, _  := s.block_repo.GetBlock(ctx, req.UserId);

    blockedPb := []*pb.User{}

    if(blocks != nil){
        for _, block := range blocks{
            user, err := s.user_repo.GetUserByID(ctx, block.BlockedId)
            if err != nil {
                utils.Logger.Info("Fail getting blocked user data", zap.String("user_id", req.UserId))
                return &pb.GetBlockResponse{
                    Success: false,
                    Message: "Fail getting blocked user data",
                }
            }

            pbUser := &pb.User{
                Id: user.ID,
                Name: user.Name,
                Username: user.Username,
                Email: user.Email,
                Gender: user.Gender,
                ProfilePicture: user.ProfilePicture,
                Banner: user.Banner,
                DateOfBirth: user.DateOfBirth.Format("2006-01-02"),
                IsVerified: user.IsVerified,
                IsActive: user.IsActive,
                IsBanned: user.IsBanned,
                IsPrivate: user.IsPrivate,
                Bio: user.Bio,
                CreatedAt: user.CreatedAt.Format("2006-01-02 15:04:05"),
                IsSubscribe: user.IsSubscribe,
                IsAdmin: user.IsAdmin,
            }

            blockedPb = append(blockedPb, pbUser);
        }

        utils.Logger.Info("Sucessfully retrieved blocked user", zap.String("user_id", req.UserId))
        return &pb.GetBlockResponse{
            Success: true,
            Message: "Sucessfully retrieved blocked user",
            User: blockedPb,
        }
    }else{
        utils.Logger.Info("No one blocked") 
        return &pb.GetBlockResponse{
            Success: false,
            Message: "No one blocked",
            User: nil,
        }
    }
}

func (s *UserService) CheckBlock(ctx context.Context, req *pb.CheckBlockRequest) (*pb.CheckBlockResponse) {
    follow, _  := s.block_repo.CheckBlock(ctx, req.BlockerId, req.BlockedId);

    if(follow == true){
        utils.Logger.Info("Blocked") 
        return &pb.CheckBlockResponse{
            Success: true,
            Message: "Blocked",
        }
    }else{
        utils.Logger.Info("Not Blocked") 
        return &pb.CheckBlockResponse{
            Success: false,
            Message: "Not Blocked",
        }
    }
}

func (s *UserService) SendNewsLetter(ctx context.Context, req *pb.NewsLetterRequest) (*pb.NewsLetterResponse) {
    users, _  := s.user_repo.GetAllUser(ctx);

    if users == nil {
        utils.Logger.Info("Failed send newsletter")
        return &pb.NewsLetterResponse{
            Success: true,
            Message: "Failed send newsletter",
        }
    }
    
    for _, user := range users {
        if(user.IsSubscribe){
            err := utils.SendNewsLetterEmail(user.Email, req.Message)

            if err != nil {
                utils.Logger.Error("Failed to send newsletter email to", zap.String("email", user.Email), zap.Error(err))
            }
        }
    }

    utils.Logger.Info("Sucessfully send newsletter") 
    return &pb.NewsLetterResponse{
        Success: true,
        Message: "Sucessfully send newsletter",
    }
}

func (s *UserService) VerifyUser(ctx context.Context, req *pb.VerifyUserRequest) (*pb.VerifyUserResponse) {
    user, err := s.user_repo.GetUserByID(ctx, req.Id)
    if err != nil || user == nil {
        utils.Logger.Error("User not found", zap.Error(err))
        return &pb.VerifyUserResponse{
            Success: false,
            Message: "User not found",
        }
    }

    if user.IsVerified {
        utils.Logger.Info("User already verified", zap.String("user_id", req.Id))
        return &pb.VerifyUserResponse{
            Success: false,
            Message: "User already verified",
        }
    }

    err = s.user_repo.VerifyUser(ctx, req.Id)
    if err != nil {
        utils.Logger.Error("Failed to update user verification status", zap.Error(err))
        return &pb.VerifyUserResponse{
            Success: false,
            Message: "Failed to verify user",
        }
    }

    utils.Logger.Info("User verified successfully", zap.String("user_id", req.Id))
    return &pb.VerifyUserResponse{
        Success: true,
        Message: "User verified successfully",
    }
}