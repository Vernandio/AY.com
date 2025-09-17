package handler

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"github.com/Acad600-TPA/WEB-DO-242/backend/user-service/internal/service"
	pb "github.com/Acad600-TPA/WEB-DO-242/backend/user-service/proto"
)

type UserHandler struct {
    pb.UnimplementedUserServiceServer
    service *service.UserService
}

func NewUserHandler(service *service.UserService) *UserHandler {
    return &UserHandler{service: service}
}

func (h *UserHandler) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginResponse, error) {
    res:= h.service.Login(ctx, req)

    return res, nil
}

func isAlphaSpace(s string) bool {
    pattern := `^[a-zA-Z\s]+$`
    matched, _ := regexp.MatchString(pattern, s)
    return matched
}

func isValidAge(dob string) bool {
    birthDate, err := time.Parse("2006-01-02", dob)
    if err != nil {
        fmt.Println("Error parsing date:", err)
        return false
    }

    currentDate := time.Now()

    age := currentDate.Year() - birthDate.Year()

    if currentDate.YearDay() < birthDate.YearDay() {
        age--
    }

    return age >= 13
}

func (h *UserHandler) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
    if len(req.Name) <= 4 {
        return &pb.RegisterResponse{
            Success: false,
            Message: "Name must be at least 5 characters long",
        }, nil
    }

    if !isAlphaSpace(req.Name) {
        return &pb.RegisterResponse{
            Success: false,
            Message: "Name must contain only letters and spaces",
        }, nil
    }

    emailPattern := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.com$`
    matched, _ := regexp.MatchString(emailPattern, req.Email)
    if !matched {
        return &pb.RegisterResponse{
            Success: false,
            Message: "Invalid email format. Example: user@domain.com",
        }, nil
    }

    if !isValidAge(req.DateOfBirth) {
        return &pb.RegisterResponse{
            Success: false,
            Message: "You must be at least 13 years old to register",
        }, nil
    }

    if (req.Gender != "male" && req.Gender != "female"){
        return &pb.RegisterResponse{
            Success: false,
            Message: "Gender must be either male or female",
        }, nil
    }

    if (req.GoogleId == "" && req.Password != "") {
        uppercasePattern := `.*[A-Z]`
        matchedUpper, _ := regexp.MatchString(uppercasePattern, req.Password)
        
        numberPattern := `.*\d`
        matchedNumber, _ := regexp.MatchString(numberPattern, req.Password)
        
        symbolPattern := `.*[!@#$%^&*(),.?":{}|<>]`
        matchedSymbol, _ := regexp.MatchString(symbolPattern, req.Password)
        
        if len(req.Password) < 8 {
            return &pb.RegisterResponse{
                Success: false,
                Message: "Password must be at least 8 characters long.",
            }, nil
        }
        
        if !matchedUpper {
            return &pb.RegisterResponse{
                Success: false,
                Message: "Password must contain at least one uppercase letter.",
            }, nil
        }
        
        if !matchedNumber {
            return &pb.RegisterResponse{
                Success: false,
                Message: "Password must contain at least one number.",
            }, nil
        }
        
        if !matchedSymbol {
            return &pb.RegisterResponse{
                Success: false,
                Message: "Password must contain at least one symbol.",
            }, nil
        }
    }

	res := h.service.Register(ctx, req)

	return res, nil
}

func (h *UserHandler) EditProfile(ctx context.Context, req *pb.EditProfileRequest) (*pb.EditProfileResponse, error) {
    if len(req.Name) <= 4 {
        return &pb.EditProfileResponse{
            Success: false,
            Message: "Name must be at least 5 characters long",
        }, nil
    }

    if !isAlphaSpace(req.Name) {
        return &pb.EditProfileResponse{
            Success: false,
            Message: "Name must contain only letters and spaces",
        }, nil
    }

    emailPattern := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.com$`
    matched, _ := regexp.MatchString(emailPattern, req.Email)
    if !matched {
        return &pb.EditProfileResponse{
            Success: false,
            Message: "Invalid email format. Example: user@domain.com",
        }, nil
    }

    if !isValidAge(req.DateOfBirth) || req.DateOfBirth == "" {
        return &pb.EditProfileResponse{
            Success: false,
            Message: "You must be at least 13 years old to register",
        }, nil
    }

    if (req.SecurityQuestion == ""){
        return &pb.EditProfileResponse{
            Success: false,
            Message: "You must filled the security question",
        }, nil
    }

    if (req.SecurityAnswer == ""){
        return &pb.EditProfileResponse{
            Success: false,
            Message: "You must filled the security answer",
        }, nil
    }

    if (req.OldPassword != "") {
        uppercasePattern := `.*[A-Z]`
        matchedUpper, _ := regexp.MatchString(uppercasePattern, req.NewPassword)
        
        numberPattern := `.*\d`
        matchedNumber, _ := regexp.MatchString(numberPattern, req.NewPassword)
        
        symbolPattern := `.*[!@#$%^&*(),.?":{}|<>]`
        matchedSymbol, _ := regexp.MatchString(symbolPattern, req.NewPassword)
        
        if len(req.NewPassword) < 8 {
            return &pb.EditProfileResponse{
                Success: false,
                Message: "New Password must be at least 8 characters long.",
            }, nil
        }
        
        if !matchedUpper {
            return &pb.EditProfileResponse{
                Success: false,
                Message: "New Password must contain at least one uppercase letter.",
            }, nil
        }
        
        if !matchedNumber {
            return &pb.EditProfileResponse{
                Success: false,
                Message: "New Password must contain at least one number.",
            }, nil
        }
        
        if !matchedSymbol {
            return &pb.EditProfileResponse{
                Success: false,
                Message: "New Password must contain at least one symbol.",
            }, nil
        }
    }

	res := h.service.EditProfile(ctx, req)

	return res, nil
}

func (h *UserHandler) VerifyEmail(ctx context.Context, req *pb.VerifyEmailRequest) (*pb.VerifyEmailResponse, error) {
    res := h.service.VerifyEmail(ctx, req)

    return res, nil
}

func (h *UserHandler) GetQuestion(ctx context.Context, req *pb.GetQuestionRequest) (*pb.GetQuestionResponse, error) {
    res := h.service.GetQuestion(ctx, req)

    return res, nil
}

func (h *UserHandler) GetUserById(ctx context.Context, req *pb.GetUserByIdRequest) (*pb.GetUserByIdResponse, error) {
    res := h.service.GetUserById(ctx, req)

    return res, nil
}

func (h *UserHandler) GetAllUser(ctx context.Context, req *pb.GetAllUserRequest) (*pb.GetAllUserResponse, error) {
    res := h.service.GetAllUser(ctx)

    return res, nil
}

func (h *UserHandler) CheckUserByEmail(ctx context.Context, req *pb.GetUserByEmailRequest) (*pb.GetUserByEmailResponse, error) {
    res := h.service.CheckUserByEmail(ctx, req)

    return res, nil
}

func (h *UserHandler) ResendCode(ctx context.Context, req *pb.ResendCodeRequest) (*pb.ResendCodeResponse, error) {
    res := h.service.ResendCode(ctx, req)

    return res, nil
}

func (h *UserHandler) ResetPassword(ctx context.Context, req *pb.ResetPasswordRequest) (*pb.ResetPasswordResponse, error) {
    if (req.Password != "") {
        uppercasePattern := `.*[A-Z]`
        matchedUpper, _ := regexp.MatchString(uppercasePattern, req.Password)
        
        numberPattern := `.*\d`
        matchedNumber, _ := regexp.MatchString(numberPattern, req.Password)
        
        symbolPattern := `.*[!@#$%^&*(),.?":{}|<>]`
        matchedSymbol, _ := regexp.MatchString(symbolPattern, req.Password)
        
        if len(req.Password) < 8 {
            return &pb.ResetPasswordResponse{
                Success: false,
                Message: "Password must be at least 8 characters long.",
            }, nil
        }
        
        if !matchedUpper {
            return &pb.ResetPasswordResponse{
                Success: false,
                Message: "Password must contain at least one uppercase letter.",
            }, nil
        }
        
        if !matchedNumber {
            return &pb.ResetPasswordResponse{
                Success: false,
                Message: "Password must contain at least one number.",
            }, nil
        }
        
        if !matchedSymbol {
            return &pb.ResetPasswordResponse{
                Success: false,
                Message: "Password must contain at least one symbol.",
            }, nil
        }
    }
    res := h.service.ResetPassword(ctx, req)

    return res, nil
}


func (h *UserHandler) DecodeJWT(ctx context.Context, req *pb.DecodeJWTRequest) (*pb.DecodeJWTResponse, error) {
    res := h.service.DecodeJWT(ctx, req)

    return res, nil
}

func (h *UserHandler) RefreshJWT(ctx context.Context, req *pb.RefreshJWTRequest) (*pb.RefreshJWTResponse, error) {
    res := h.service.RefreshJWT(ctx, req)

    return res, nil
}

func (h *UserHandler) Ban(ctx context.Context, req *pb.BanRequest) (*pb.BanResponse, error) {
    res := h.service.BanUser(ctx, req)

    return res, nil
}

func (h *UserHandler) Unban(ctx context.Context, req *pb.UnbanRequest) (*pb.UnbanResponse, error) {
    res := h.service.UnbanUser(ctx, req)

    return res, nil
}

func (h *UserHandler) Deactivate(ctx context.Context, req *pb.DeactivateRequest) (*pb.DeactivateResponse, error) {
    res := h.service.Deactivate(ctx, req)

    return res, nil
}

func (h *UserHandler) SetPrivate(ctx context.Context, req *pb.SetPrivateRequest) (*pb.SetPrivateResponse, error) {
    res := h.service.SetPrivate(ctx, req)

    return res, nil
}

//Follow
func (h *UserHandler) Follow(ctx context.Context, req *pb.FollowRequest) (*pb.FollowResponse, error) {
    res := h.service.Follow(ctx, req)

    return res, nil
}

func (h *UserHandler) Unfollow(ctx context.Context, req *pb.UnfollowRequest) (*pb.UnfollowResponse, error) {
    res := h.service.Unfollow(ctx, req)

    return res, nil
}

func (h *UserHandler) CountFollowers(ctx context.Context, req *pb.CountFollowersRequest) (*pb.CountFollowersResponse, error) {
    res := h.service.CountFollowers(ctx, req)

    return res, nil
}

func (h *UserHandler) CountFollowing(ctx context.Context, req *pb.CountFollowingRequest) (*pb.CountFollowingResponse, error) {
    res := h.service.CountFollowing(ctx, req)

    return res, nil
}

func (h *UserHandler) CheckFollow(ctx context.Context, req *pb.CheckFollowRequest) (*pb.CheckFollowResponse, error) {
    res := h.service.CheckFollow(ctx, req)

    return res, nil
}

func (h *UserHandler) GetFriends(ctx context.Context, req *pb.GetFriendsRequest) (*pb.GetFriendsResponse, error) {
    res := h.service.GetFriends(ctx, req)

    return res, nil
}

func (h *UserHandler) CheckFollower(ctx context.Context, req *pb.CheckFollowerRequest) (*pb.CheckFollowerResponse, error) {
    res := h.service.CheckFollower(ctx, req)

    return res, nil
}

func (h *UserHandler) GetUserByUsername(ctx context.Context, req *pb.GetUserByUsernameRequest) (*pb.GetUserByUsernameResponse, error) {
    res := h.service.GetUserByUsername(ctx, req)

    return res, nil
}

func (h *UserHandler) Block(ctx context.Context, req *pb.BlockRequest) (*pb.BlockResponse, error) {
    res := h.service.Block(ctx, req)

    return res, nil
}

func (h *UserHandler) Unblock(ctx context.Context, req *pb.UnblockRequest) (*pb.UnblockResponse, error) {
    res := h.service.Unblock(ctx, req)

    return res, nil
}

func (h *UserHandler) GetBlock(ctx context.Context, req *pb.GetBlockRequest) (*pb.GetBlockResponse, error) {
    res := h.service.GetBlock(ctx, req)

    return res, nil
}

func (h *UserHandler) CheckBlock(ctx context.Context, req *pb.CheckBlockRequest) (*pb.CheckBlockResponse, error) {
    res := h.service.CheckBlock(ctx, req)

    return res, nil
}

func (h *UserHandler) NewsLetter(ctx context.Context, req *pb.NewsLetterRequest) (*pb.NewsLetterResponse, error) {
    res := h.service.SendNewsLetter(ctx, req)

    return res, nil
}

func (h *UserHandler) VerifyUser(ctx context.Context, req *pb.VerifyUserRequest) (*pb.VerifyUserResponse, error) {
    res := h.service.VerifyUser(ctx, req)

    return res, nil
}