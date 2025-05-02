package controller

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"

	"github.com/RyeT7/WEB-RU-242/internal/domain/services"
	"github.com/RyeT7/WEB-RU-242/internal/errorhandler"
	"github.com/RyeT7/WEB-RU-242/internal/infrastructure/config"
	"github.com/RyeT7/WEB-RU-242/internal/infrastructure/repository"
	"github.com/RyeT7/WEB-RU-242/pb/auth"
	"github.com/RyeT7/WEB-RU-242/pb/email"
	"github.com/RyeT7/WEB-RU-242/pb/user"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	googleoauth "google.golang.org/api/oauth2/v2"
	"google.golang.org/api/option"
	"google.golang.org/grpc"
)

type AuthGRPCHandler struct {
	userClient  *services.UserServiceClient
	emailClient *services.EmailServiceClient
	repository  *repository.AuthRepository
	auth.UnimplementedAuthServiceServer
}

func NewAuthGRPCHandler(
	grpc *grpc.Server,
	userClient *services.UserServiceClient,
	emailClient *services.EmailServiceClient,
	repository *repository.AuthRepository,
) {
	gRPCHandler := &AuthGRPCHandler{
		userClient:  userClient,
		emailClient: emailClient,
		repository:  repository,
	}

	auth.RegisterAuthServiceServer(grpc, gRPCHandler)
}
func GenerateOTP() (string, error) {
	otp, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%06d", otp), nil
}

func (h *AuthGRPCHandler) SendOTP(ctx context.Context, req *auth.SendOTPRequest) (*auth.SendOTPResponse, error) {
	otp, err := GenerateOTP()
	if err != nil {
		return &auth.SendOTPResponse{}, nil
	}

	sendMessageReq := &email.SendEmailRequest{
		Subject:   "AY.com OTP",
		Content:   fmt.Sprintf("Your OTP code is %s", otp),
		Recipient: req.Email,
	}

	err = h.repository.CreateOTP(ctx, otp, req.Email)
	if err != nil {
		return &auth.SendOTPResponse{}, err
	}

	mresp, err := h.emailClient.SendMessage(ctx, sendMessageReq)
	if err != nil {
		return &auth.SendOTPResponse{}, err
	}

	return &auth.SendOTPResponse{
		Status: true,
		Time:   mresp.Time,
	}, nil
}

func (h *AuthGRPCHandler) RegisterUser(ctx context.Context, req *auth.RegisterUserRequest) (*auth.RegisterUserResponse, error) {
	getOtp, err := h.repository.GetOTP(ctx, req.Email)
	if err != nil {
		return &auth.RegisterUserResponse{}, err
	}

	if getOtp.OTP != req.Otp {
		return &auth.RegisterUserResponse{
			Status: false,
		}, nil
	}

	createUserReq := &user.CreateUserRequest{
		Name:                      req.Name,
		Username:                  req.Username,
		Email:                     req.Email,
		Password:                  req.Password,
		Gender:                    req.Gender,
		ProfilePicture:            req.ProfilePicture,
		ProfilePictureContentType: req.ProfilePictureContentType,
		Banner:                    req.Banner,
		BannerContentType:         req.BannerContentType,
		Dob:                       req.Dob,
		SecurityQuestion:          req.SecurityQuestion,
		SecurityAnswer:            req.SecurityAnswer,
	}

	uresp, err := h.userClient.CreateUser(ctx, createUserReq)
	if err != nil {
		return nil, err
	}

	resp := &auth.RegisterUserResponse{
		Status: uresp.Status,
	}

	return resp, nil
}

func (c *AuthGRPCHandler) LoginUser(ctx context.Context, req *auth.LoginUserRequest) (*auth.LoginUserResponse, error) {
	getUserByEmailReq := &user.GetUserByEmailRequest{
		Email: req.Email,
	}

	uresp, err := c.userClient.GetUserByEmail(ctx, getUserByEmailReq)
	if err != nil {
		return nil, err
	}

	if uresp.User.Password != req.Password {
		return nil, errorhandler.ErrInvalidCredentials
	}

	accessToken, err := CreateAccessToken(uresp.User.UserID)
	if err != nil {
		return nil, err
	}

	refreshToken, err := CreateRefreshToken(uresp.User.UserID)
	if err != nil {
		return nil, err
	}

	return &auth.LoginUserResponse{
		Status:       uresp.Status,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (c *AuthGRPCHandler) GoogleSignIn(ctx context.Context, req *auth.GoogleSignInRequest) (*auth.GoogleSignInResponse, error) {
	clientID, err := config.Getenv("GOOGLE_CLIENT_ID")
	if err != nil {
		return &auth.GoogleSignInResponse{}, err
	}

	clientSecret, err := config.Getenv("GOOGLE_CLIENT_SECRET_ID")
	if err != nil {
		return &auth.GoogleSignInResponse{}, err
	}

	googleRedirectURI, err := config.Getenv("GOOGLE_REDIRECT_URI")
	if err != nil {
		return &auth.GoogleSignInResponse{}, err
	}

	oauthConfig := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  googleRedirectURI,
		Scopes: []string{
			"openid",
			"https://www.googleapis.com/auth/userinfo.email",
			"https://www.googleapis.com/auth/userinfo.profile",
		},
		Endpoint: google.Endpoint,
	}

	token, err := oauthConfig.Exchange(ctx, req.Code)
	if err != nil {
		return &auth.GoogleSignInResponse{}, err
	}

	client := oauthConfig.Client(ctx, token)

	service, err := googleoauth.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return &auth.GoogleSignInResponse{}, err
	}

	userInfo, err := service.Userinfo.Get().Do()
	if err != nil {
		return &auth.GoogleSignInResponse{}, err
	}

	createUserReq := &user.CreateGoogleUserRequest{
		Googleid:       userInfo.Id,
		Name:           userInfo.Name,
		Email:          userInfo.Email,
		Gender:         userInfo.Gender,
		ProfilePicture: userInfo.Picture,
	}

	_, err = c.userClient.CreateGoogleUser(ctx, createUserReq)
	if err != nil {
		return &auth.GoogleSignInResponse{}, err
	}

	return &auth.GoogleSignInResponse{
		Status: true,
	}, nil
}
