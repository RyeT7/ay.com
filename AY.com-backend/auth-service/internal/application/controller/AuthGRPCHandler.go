package controller

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/RyeT7/WEB-RU-242/internal/domain/services"
	"github.com/RyeT7/WEB-RU-242/internal/errorhandler"
	"github.com/RyeT7/WEB-RU-242/internal/infrastructure/config"
	"github.com/RyeT7/WEB-RU-242/internal/infrastructure/jwtutil"
	"github.com/RyeT7/WEB-RU-242/internal/infrastructure/repository"
	"github.com/RyeT7/WEB-RU-242/pb/auth"
	"github.com/RyeT7/WEB-RU-242/pb/email"
	"github.com/RyeT7/WEB-RU-242/pb/user"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	googleoauth "google.golang.org/api/oauth2/v2"
	"google.golang.org/api/option"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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

	sendMessageReq := &email.SendEmailRequest{
		Subject:   "AY.com Registration Successful",
		Content:   "Congratulations! You have successfully registered on AY.com.",
		Recipient: req.Email,
	}
	_, err = h.emailClient.SendMessage(ctx, sendMessageReq)
	if err != nil {
		return &auth.RegisterUserResponse{}, err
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

	accessToken, err := CreateAccessToken(uresp.User.UserID, uresp.User.Role)
	if err != nil {
		return nil, err
	}

	refreshToken, err := CreateRefreshToken(uresp.User.UserID, uresp.User.Role)
	if err != nil {
		return nil, err
	}

	// err = c.repository.SaveRefreshToken(ctx, uresp.User.UserID, refreshToken)
	// if err != nil {
	// 	return nil, err
	// }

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

	getUserbyGoogleIdReq := &user.GetUserByGoogleIDRequest{
		Googleid: userInfo.Id,
	}

	gidresp, err := c.userClient.GetUserByGoogleID(ctx, getUserbyGoogleIdReq)
	if err == nil && (gidresp.User.Username != "") {
		accessToken, err := CreateAccessToken(gidresp.User.UserID, gidresp.User.Role)
		if err != nil {
			return nil, err
		}

		refreshToken, err := CreateRefreshToken(gidresp.User.UserID, gidresp.User.UserID)
		if err != nil {
			return nil, err
		}

		// err = c.repository.SaveRefreshToken(ctx, gidresp.User.UserID, refreshToken)
		// if err != nil {
		// 	return nil, err
		// }

		return &auth.GoogleSignInResponse{
			Status:       true,
			Login:        true,
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			UserID:       nil,
		}, nil
	}

	if status.Code(err) == codes.NotFound {
		createUserReq := &user.CreateGoogleUserRequest{
			Googleid: userInfo.Id,
			Name:     userInfo.Name,
			Email:    userInfo.Email,
			Gender:   userInfo.Gender,
		}

		_, err = c.userClient.CreateGoogleUser(ctx, createUserReq)
		if err != nil {
			return &auth.GoogleSignInResponse{}, err
		}
	} else if err != nil {
		return &auth.GoogleSignInResponse{}, err
	}

	gid, err := c.userClient.GetUserByGoogleID(ctx, &user.GetUserByGoogleIDRequest{Googleid: userInfo.Id})
	if err != nil {
		return &auth.GoogleSignInResponse{}, err
	}

	return &auth.GoogleSignInResponse{
		Status:       true,
		Login:        false,
		AccessToken:  "",
		RefreshToken: "",
		UserID:       &gid.User.UserID,
	}, nil
}

func (c *AuthGRPCHandler) Refresh(ctx context.Context, req *auth.RefreshRequest) (*auth.RefreshResponse, error) {
	if len(strings.Split(req.RefreshToken, ".")) != 3 {
		return nil, status.Error(codes.InvalidArgument, "malformed refresh token")
	}

	token, err := jwt.ParseWithClaims(req.RefreshToken, &jwtutil.JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		_, ok := token.Method.(*jwt.SigningMethodHMAC)
		if !ok {
			return nil, errors.New("unexpected signing method")
		}
		return jwtutil.RefreshTokenSecret, nil
	})
	if err != nil {
		return &auth.RefreshResponse{}, err
	}

	claims, ok := token.Claims.(*jwtutil.JWTClaims)
	if !ok || !token.Valid {
		return &auth.RefreshResponse{}, err
	}

	// storedRefreshToken, err := c.repository.GetRefreshToken(ctx, claims.UserID)
	// log.Print(claims.UserID)
	// log.Printf("stored refresh token: %v", *storedRefreshToken)
	// log.Printf("requested refresh token: %v", req.RefreshToken)
	// if err != nil {
	// 	return &auth.RefreshResponse{}, err
	// }

	// if storedRefreshToken == nil || *storedRefreshToken != req.RefreshToken {
	// 	return nil, status.Error(codes.PermissionDenied, "stored refresh token and provided token are different")
	// }

	newAccessToken, err := CreateAccessToken(claims.UserID, claims.UserRole)
	if err != nil {
		return &auth.RefreshResponse{}, err
	}

	newRefreshToken, err := CreateRefreshToken(claims.UserID, claims.UserRole)
	if err != nil {
		return &auth.RefreshResponse{}, err
	}

	// err = c.repository.SaveRefreshToken(ctx, claims.UserID, newRefreshToken)
	// if err != nil {
	// 	return &auth.RefreshResponse{}, err
	// }

	return &auth.RefreshResponse{
		Status:       true,
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
	}, nil
}

func (c *AuthGRPCHandler) Logout(ctx context.Context, req *auth.LogoutRequest) (*auth.LogoutResponse, error) {
	token, err := jwt.ParseWithClaims(req.RefreshToken, &jwtutil.JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		_, ok := token.Method.(*jwt.SigningMethodHMAC)
		if !ok {
			return nil, errors.New("wrong signing method")
		}
		return jwtutil.RefreshTokenSecret, nil
	})
	if err != nil {
		return &auth.LogoutResponse{}, err
	}

	_, ok := token.Claims.(*jwtutil.JWTClaims)
	if !ok || !token.Valid {
		return &auth.LogoutResponse{}, status.Error(codes.PermissionDenied, "token is not valid")
	}

	// err = c.repository.DeleteRefreshToken(ctx, claims.UserID)
	// if err != nil {
	// 	return &auth.LogoutResponse{}, err
	// }

	return &auth.LogoutResponse{
		Status: true,
	}, nil
}

func (c *AuthGRPCHandler) AccessTokenToUser(ctx context.Context, req *auth.AccessTokenToUserRequest) (*auth.AccessTokenToUserResponse, error) {
	token, err := jwt.ParseWithClaims(req.AccessToken, &jwtutil.JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		_, ok := token.Method.(*jwt.SigningMethodHMAC)
		if !ok {
			return nil, errors.New("wrong signing method")
		}
		return jwtutil.AccessTokenSecret, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*jwtutil.JWTClaims)
	if !ok || !token.Valid {
		return nil, status.Error(codes.PermissionDenied, "invalid access token")
	}
	return &auth.AccessTokenToUserResponse{
		Status:   true,
		UserId:   claims.UserID,
		UserRole: claims.UserRole,
	}, nil
}
