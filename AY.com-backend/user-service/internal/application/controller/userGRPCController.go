package controller

import (
	"context"
	"errors"
	"log"
	"os"

	"github.com/RyeT7/WEB-RU-242/internal/domain/entities"
	"github.com/RyeT7/WEB-RU-242/internal/domain/services"
	"github.com/RyeT7/WEB-RU-242/internal/infrastructure/repository"
	"github.com/RyeT7/WEB-RU-242/internal/util"
	"github.com/RyeT7/WEB-RU-242/pb/interaction"
	"github.com/RyeT7/WEB-RU-242/pb/media"
	"github.com/RyeT7/WEB-RU-242/pb/user"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"
)

type UserGRPCHandler struct {
	userRepository    repository.UserRepository
	mediaClient       services.MediaServiceClient
	interactionClient services.InteractionServiceClient
	user.UnimplementedUserServiceServer
}

func NewUserGRPCHandler(grpc *grpc.Server, userRepository repository.UserRepository, media services.MediaServiceClient, interaction services.InteractionServiceClient) {
	gRPCHandler := &UserGRPCHandler{
		userRepository:    userRepository,
		mediaClient:       media,
		interactionClient: interaction,
	}

	user.RegisterUserServiceServer(grpc, gRPCHandler)
}

func (c *UserGRPCHandler) CreateGoogleUser(ctx context.Context, req *user.CreateGoogleUserRequest) (*user.CreateGoogleUserResponse, error) {
	u := entities.User{
		UserID:   uuid.New(),
		GoogleID: req.Googleid,
		Name:     req.Name,
		Email:    req.Email,
		Gender:   req.Gender,
	}

	err := c.userRepository.CreateUser(u)
	if err != nil {
		return &user.CreateGoogleUserResponse{}, err
	}

	return &user.CreateGoogleUserResponse{
		Status: true,
	}, nil
}

func (c *UserGRPCHandler) GetUser(ctx context.Context, req *user.GetUserRequest) (*user.GetUserResponse, error) {
	userId, err := uuid.Parse(req.UserID)
	if err != nil {
		return nil, err
	}

	u, err := c.userRepository.GetUserById(userId)

	if err == gorm.ErrRecordNotFound {
		return &user.GetUserResponse{
			Status: false,
			User:   &user.User{},
		}, nil
	}

	// Check if user is verified
	isVerified, err := c.userRepository.IsUserVerified(u.UserID)
	if err != nil {
		log.Printf("Error checking verification status for user %s: %v", u.UserID, err)
		isVerified = false
	}

	return &user.GetUserResponse{
		Status: true,
		User: &user.User{
			UserID:         u.UserID.String(),
			Name:           u.Name,
			Username:       u.Username,
			Email:          u.Email,
			Password:       u.Password,
			Gender:         u.Gender,
			ProfilePicture: u.ProfilePicture,
			Banner:         u.Banner,
			Dob:            timestamppb.New(u.Dob),
			Role:           u.Role,
			IsVerified:     isVerified,
		},
	}, nil
}

func (c *UserGRPCHandler) GetUserProfile(ctx context.Context, req *user.GetUserProfileRequest) (*user.GetUserProfileResponse, error) {
	u, err := c.userRepository.GetUserByUsername(req.Username)

	if err != nil {
		return nil, err
	}

	// Check if user is verified
	isVerified, err := c.userRepository.IsUserVerified(u.UserID)
	if err != nil {
		log.Printf("Error checking verification status for user %s: %v", u.UserID, err)
		isVerified = false
	}

	return &user.GetUserProfileResponse{
		Status:         true,
		Name:           u.Name,
		Username:       u.Username,
		ProfilePicture: u.ProfilePicture,
		Banner:         u.Banner,
		JoinedWhen:     timestamppb.New(u.CreatedAt),
		FollowersCount: int64(u.FollowersCount),
		FollowingCount: int64(u.FollowingCount),
		Bio:            u.Bio,
		IsFollowing:    false,
		IsFollower:     false,
		IsVerified:     isVerified,
		IsBlocked:      false,
		IsPrivate:      false,
		IsCurrentUser:  u.UserID.String() == req.CurrUserId,
	}, nil
}

func (c *UserGRPCHandler) GetAllUserProfiles(ctx context.Context, req *user.GetAllUserProfilesRequest) (*user.GetAllUserProfilesResponse, error) {
	users, err := c.userRepository.GetUsers(
		req.IncludeNotAllowedUserIds,
		make([]string, 0),
		req.BySearch,
		req.Query,
		req.ByProvidedIds,
		req.UserIds,
		req.HasLimit,
		int(req.Limit),
		req.ByPage,
		int(req.Page),
		req.OrderDescBy,
		req.OrderAscBy,
		req.IncludeUser,
		req.UserId,
	)
	if err != nil {
		return &user.GetAllUserProfilesResponse{}, err
	}
	profiles := make([]*user.UserProfile, 0)

	for _, u := range users {
		isVerified, err := c.userRepository.IsUserVerified(u.UserID)
		if err != nil {
			log.Printf("Error checking verification status for user %s: %v", u.UserID, err)
			isVerified = false
		}

		profiles = append(profiles, &user.UserProfile{
			Name:           u.Name,
			Username:       u.Username,
			ProfilePicture: u.ProfilePicture,
			IsVerified:     isVerified,
			IsBlocked:      false,
			IsPrivate:      false,
		})
	}

	return &user.GetAllUserProfilesResponse{
		Status:       true,
		UserProfiles: profiles,
	}, nil
}

func (c *UserGRPCHandler) CreateUser(ctx context.Context, req *user.CreateUserRequest) (*user.CreateUserResponse, error) {
	userId := uuid.New()

	profilePicture, err := c.mediaClient.UploadProfilePicture(
		ctx,
		&media.UploadProfilePictureRequest{
			UserID:      userId.String(),
			Image:       req.ProfilePicture,
			ContentType: *req.ProfilePictureContentType,
		},
	)
	if err != nil {
		log.Panic(err)
	}

	banner, err := c.mediaClient.UploadBanner(
		ctx,
		&media.UploadBannerRequest{
			UserID:      userId.String(),
			Image:       req.Banner,
			ContentType: *req.BannerContentType,
		},
	)
	if err != nil {
		log.Panic(err)
	}

	tx := c.userRepository.Database.Begin()

	questionId, err := c.userRepository.GetSecurityByQuestion(req.SecurityQuestion)
	if err != nil {
		tx.Rollback()
		return &user.CreateUserResponse{}, err
	}

	err = c.userRepository.AddUserSecurity(userId, *questionId, req.SecurityAnswer)
	if err != nil {
		tx.Rollback()
		return &user.CreateUserResponse{}, err
	}

	u := entities.User{
		UserID:         userId,
		Name:           req.Name,
		Username:       req.Username,
		Email:          req.Email,
		Password:       req.Password,
		Gender:         req.Gender,
		ProfilePicture: profilePicture.ImageURL,
		Banner:         banner.ImageURL,
		Dob:            req.Dob.AsTime(),
	}

	err = c.userRepository.CreateUser(u)
	if err != nil {
		tx.Rollback()
		return &user.CreateUserResponse{}, err
	}

	tx.Commit()

	return &user.CreateUserResponse{Status: true}, nil
}

func (c *UserGRPCHandler) GetUserByEmail(ctx context.Context, req *user.GetUserByEmailRequest) (*user.GetUserByEmailResponse, error) {
	u, err := c.userRepository.GetUserByEmail(req.Email)
	if err != nil {
		return &user.GetUserByEmailResponse{
			Status: false,
			User:   &user.User{},
		}, err
	}

	return &user.GetUserByEmailResponse{
		Status: true,
		User: &user.User{
			UserID:         u.UserID.String(),
			Name:           u.Name,
			Username:       u.Username,
			Email:          u.Email,
			Password:       u.Password,
			Gender:         u.Gender,
			ProfilePicture: u.ProfilePicture,
			Banner:         u.Banner,
			Dob:            timestamppb.New(u.Dob),
			Role:           u.Role,
		},
	}, nil
}

func (c *UserGRPCHandler) GetUserByGoogleID(ctx context.Context, req *user.GetUserByGoogleIDRequest) (*user.GetUserByGoogleIDResponse, error) {
	u, err := c.userRepository.GetUserByGoogleID(req.Googleid)
	if err != nil {
		return &user.GetUserByGoogleIDResponse{}, err
	}

	return &user.GetUserByGoogleIDResponse{
		Status: true,
		User: &user.User{
			UserID:         u.UserID.String(),
			Name:           u.Name,
			Username:       u.Username,
			Email:          u.Email,
			Password:       u.Password,
			Gender:         u.Gender,
			ProfilePicture: u.ProfilePicture,
			Banner:         u.Banner,
			Dob:            &timestamppb.Timestamp{},
			Role:           u.Role,
		},
	}, nil
}

func (c *UserGRPCHandler) CheckEmail(ctx context.Context, req *user.CheckEmailRequest) (*user.CheckEmailResponse, error) {
	_, err := c.userRepository.GetUserByEmail(req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &user.CheckEmailResponse{
				Status:    true,
				Available: false,
			}, nil
		} else {
			return &user.CheckEmailResponse{}, nil
		}
	}

	return &user.CheckEmailResponse{
		Status:    true,
		Available: true,
	}, nil
}

func (c *UserGRPCHandler) CheckUsername(ctx context.Context, req *user.CheckUsernameRequest) (*user.CheckUsernameResponse, error) {
	_, err := c.userRepository.GetUserByUsername(req.Username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &user.CheckUsernameResponse{
				Status:    true,
				Available: false,
			}, nil
		} else {
			return &user.CheckUsernameResponse{}, nil
		}
	}

	return &user.CheckUsernameResponse{
		Status:    true,
		Available: true,
	}, nil
}

func (c *UserGRPCHandler) GetSecurityQuestions(ctx context.Context, req *user.Empty) (*user.GetSecurityQuestionsResponse, error) {
	questions, err := c.userRepository.GetSecurityQuestions()
	if err != nil {
		return &user.GetSecurityQuestionsResponse{}, err
	}

	var questionStr []string
	for _, question := range *questions {
		questionStr = append(questionStr, question.QuestionContent)
	}

	return &user.GetSecurityQuestionsResponse{
		Status:    true,
		Questions: questionStr,
	}, nil
}

func (c *UserGRPCHandler) UpdateUserGoogle(ctx context.Context, req *user.UpdateUserGoogleRequest) (*user.UpdateUserGoogleResponse, error) {
	profilePicture, err := c.mediaClient.UploadProfilePicture(
		ctx,
		&media.UploadProfilePictureRequest{
			UserID:      req.UserID,
			Image:       req.ProfilePicture,
			ContentType: *req.ProfilePictureContentType,
		},
	)
	if err != nil {
		log.Panic(err)
	}

	banner, err := c.mediaClient.UploadBanner(
		ctx,
		&media.UploadBannerRequest{
			UserID:      req.UserID,
			Image:       req.Banner,
			ContentType: *req.BannerContentType,
		},
	)
	if err != nil {
		log.Panic(err)
	}

	userm := entities.User{
		Username:       req.Username,
		Gender:         req.Gender,
		ProfilePicture: profilePicture.ImageURL,
		Banner:         banner.ImageURL,
		Dob:            req.Dob.AsTime(),
	}

	userId, err := uuid.Parse(req.UserID)
	if err != nil {
		return &user.UpdateUserGoogleResponse{}, err
	}

	tx := c.userRepository.Database.Begin()

	err = c.userRepository.UpdateUser(userId, userm)
	if err != nil {
		tx.Rollback()
		return &user.UpdateUserGoogleResponse{}, err
	}

	questionId, err := c.userRepository.GetSecurityByQuestion(req.SecurityQuestion)
	if err != nil {
		tx.Rollback()
		return &user.UpdateUserGoogleResponse{}, err
	}

	err = c.userRepository.AddUserSecurity(userId, *questionId, req.SecurityAnswer)
	if err != nil {
		tx.Rollback()
		return &user.UpdateUserGoogleResponse{}, err
	}

	tx.Commit()

	return &user.UpdateUserGoogleResponse{
		Status: true,
	}, nil
}

func (c *UserGRPCHandler) GetUserByUsername(ctx context.Context, req *user.GetUserByUsernameRequest) (*user.GetUserByUsernameResponse, error) {
	u, err := c.userRepository.GetUserByUsername(req.Username)
	if err != nil {
		return &user.GetUserByUsernameResponse{
			Status: false,
			User:   &user.User{},
		}, err
	}

	// Check if user is verified
	isVerified, err := c.userRepository.IsUserVerified(u.UserID)
	if err != nil {
		log.Printf("Error checking verification status for user %s: %v", u.UserID, err)
		isVerified = false
	}

	return &user.GetUserByUsernameResponse{
		Status: true,
		User: &user.User{
			UserID:         u.UserID.String(),
			Name:           u.Name,
			Username:       u.Username,
			Email:          u.Email,
			Password:       u.Password,
			Gender:         u.Gender,
			ProfilePicture: u.ProfilePicture,
			Banner:         u.Banner,
			Dob:            timestamppb.New(u.Dob),
			Role:           u.Role,
			IsVerified:     isVerified},
	}, nil
}

func (c *UserGRPCHandler) FollowUser(ctx context.Context, req *user.UserFollowUserRequest) (*user.UserFollowUserResponse, error) {
	followingUser, err := c.userRepository.GetUserByUsername(req.FollowingUsername)
	if err != nil {
		return &user.UserFollowUserResponse{}, err
	}

	if followingUser.UserID.String() == req.UserID {
		return &user.UserFollowUserResponse{}, errors.New("cannot follow yourself")
	}

	followReq := &interaction.FollowUserRequest{
		UserId:      req.UserID,
		FollowingId: followingUser.UserID.String(),
	}

	resp, err := c.interactionClient.FollowUser(ctx, followReq)
	if err != nil {
		return &user.UserFollowUserResponse{}, err
	}

	if resp.Followed {
		err = c.userRepository.FollowUser(req.UserID, followingUser.UserID.String())
		if err != nil {
			return &user.UserFollowUserResponse{}, err
		}
	} else {
		err = c.userRepository.UnfollowUser(req.UserID, followingUser.UserID.String())
		if err != nil {
			return &user.UserFollowUserResponse{}, err
		}
	}

	updatedFollowingUser, err := c.userRepository.GetUserById(followingUser.UserID)
	if err != nil {
		return &user.UserFollowUserResponse{}, err
	}

	log.Print(updatedFollowingUser.FollowersCount)

	return &user.UserFollowUserResponse{
		Status:                 resp.Status,
		FollowingFollowerCount: int64(updatedFollowingUser.FollowersCount),
	}, nil
}

func (c *UserGRPCHandler) CreatePremiumRequest(ctx context.Context, req *user.CreatePremiumRequestRequest) (*user.CreatePremiumRequestResponse, error) {
	userId, err := uuid.Parse(req.UserID)
	if err != nil {
		return &user.CreatePremiumRequestResponse{
			Status:  false,
			Message: "Invalid user ID",
		}, err
	}

	encryptionKey := os.Getenv("ENCRYPTION_KEY")

	encryptedNICN, err := util.EncryptData(req.IdentityCardNumber, encryptionKey)
	if err != nil {
		return &user.CreatePremiumRequestResponse{
			Status:  false,
			Message: "Failed to process request",
		}, err
	}
	mediaResp, err := c.mediaClient.UploadPremiumPicture(ctx, &media.UploadPremiumPictureRequest{
		UserID:      req.UserID,
		Picture:     req.FacePhoto,
		ContentType: req.FacePhotoType,
	})
	if err != nil {
		return &user.CreatePremiumRequestResponse{
			Status:  false,
			Message: "Failed to upload verification photo",
		}, err
	}

	premiumRequest := entities.PremiumRequest{
		RequestId:              uuid.New(),
		UserID:                 userId,
		EncryptedNICN:          encryptedNICN,
		Reason:                 req.VerificationReason,
		FaceVerificationPicURL: mediaResp.PictureURL,
		Status:                 "pending",
	}

	err = c.userRepository.CreatePremiumRequest(premiumRequest)
	if err != nil {
		return &user.CreatePremiumRequestResponse{
			Status:  false,
			Message: "Failed to create premium request",
		}, err
	}

	return &user.CreatePremiumRequestResponse{
		Status:  true,
		Message: "Premium request submitted successfully",
	}, nil
}

func (c *UserGRPCHandler) GetAllPendingPremiumRequests(ctx context.Context, req *user.Empty) (*user.GetAllPendingPremiumRequestsResponse, error) {
	requests, err := c.userRepository.GetAllPendingPremiumRequests()
	if err != nil {
		return &user.GetAllPendingPremiumRequestsResponse{
			Status: false,
		}, err
	}

	encryptionKey := os.Getenv("ENCRYPTION_KEY")

	var premiumRequests []*user.PremiumRequest
	for _, req := range *requests {
		// Decrypt the NICN
		decryptedNICN, err := util.DecryptData(req.EncryptedNICN, encryptionKey)
		if err != nil {
			log.Printf("Error decrypting NICN for request %s: %v", req.RequestId.String(), err)
			decryptedNICN = "****-****-****" // Fallback if decryption fails
		}

		// Get user details
		userEntity, err := c.userRepository.GetUserById(req.UserID)
		var userName, userUsername, userProfilePicture string
		if err != nil {
			log.Printf("Error getting user details for user %s: %v", req.UserID.String(), err)
			userName = "Unknown User"
			userUsername = "unknown"
			userProfilePicture = "/default.jpg"
		} else {
			userName = userEntity.Name
			userUsername = userEntity.Username
			userProfilePicture = userEntity.ProfilePicture
		}

		premiumRequests = append(premiumRequests, &user.PremiumRequest{
			RequestId:              req.RequestId.String(),
			UserID:                 req.UserID.String(),
			UserName:               userName,
			UserUsername:           userUsername,
			UserProfilePicture:     userProfilePicture,
			EncryptedNICN:          req.EncryptedNICN,
			DecryptedNICN:          decryptedNICN,
			Reason:                 req.Reason,
			FaceVerificationPicURL: req.FaceVerificationPicURL,
			Status:                 req.Status,
			CreatedAt:              timestamppb.New(req.CreatedAt),
			UpdatedAt:              timestamppb.New(req.UpdatedAt),
		})
	}

	return &user.GetAllPendingPremiumRequestsResponse{
		Status:   true,
		Requests: premiumRequests,
	}, nil
}

func (c *UserGRPCHandler) ApprovePremiumRequest(ctx context.Context, req *user.ApprovePremiumRequestRequest) (*user.ApprovePremiumRequestResponse, error) {
	requestId, err := uuid.Parse(req.RequestId)
	if err != nil {
		return &user.ApprovePremiumRequestResponse{
			Status:  false,
			Message: "Invalid request ID",
		}, err
	}

	err = c.userRepository.ApprovePremiumRequest(requestId)
	if err != nil {
		return &user.ApprovePremiumRequestResponse{
			Status:  false,
			Message: "Failed to approve premium request",
		}, err
	}

	return &user.ApprovePremiumRequestResponse{
		Status:  true,
		Message: "Premium request approved successfully",
	}, nil
}

func (c *UserGRPCHandler) RejectPremiumRequest(ctx context.Context, req *user.RejectPremiumRequestRequest) (*user.RejectPremiumRequestResponse, error) {
	requestId, err := uuid.Parse(req.RequestId)
	if err != nil {
		return &user.RejectPremiumRequestResponse{
			Status:  false,
			Message: "Invalid request ID",
		}, err
	}

	err = c.userRepository.RejectPremiumRequest(requestId)
	if err != nil {
		return &user.RejectPremiumRequestResponse{
			Status:  false,
			Message: "Failed to reject premium request",
		}, err
	}

	return &user.RejectPremiumRequestResponse{
		Status:  true,
		Message: "Premium request rejected successfully",
	}, nil
}

func (c *UserGRPCHandler) GetUserPremiumStatus(ctx context.Context, req *user.GetUserPremiumStatusRequest) (*user.GetUserPremiumStatusResponse, error) {
	userId, err := uuid.Parse(req.UserID)
	if err != nil {
		return &user.GetUserPremiumStatusResponse{
			Status: false,
		}, err
	}

	isPremium, hasPendingRequest, err := c.userRepository.GetUserPremiumStatus(userId)
	if err != nil {
		return &user.GetUserPremiumStatusResponse{
			Status: false,
		}, err
	}

	return &user.GetUserPremiumStatusResponse{
		Status:              true,
		IsPremium:           isPremium,
		PendingVerification: hasPendingRequest,
	}, nil
}

func (c *UserGRPCHandler) GetUserSecurityQuestionByEmail(ctx context.Context, req *user.GetUserSecurityQuestionByEmailRequest) (*user.GetUserSecurityQuestionByEmailResponse, error) {
	userSecurity, securityQuestion, err := c.userRepository.GetUserSecurityByEmail(req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &user.GetUserSecurityQuestionByEmailResponse{
				Status: false,
			}, errors.New("user not found or no security question set")
		}
		return &user.GetUserSecurityQuestionByEmailResponse{
			Status: false,
		}, err
	}
	return &user.GetUserSecurityQuestionByEmailResponse{
		Status:           true,
		SecurityQuestion: securityQuestion.QuestionContent,
		SecurityAnswer:   userSecurity.Answer,
	}, nil
}

func (c *UserGRPCHandler) UpdateUserPasswordByEmail(ctx context.Context, req *user.UpdateUserPasswordByEmailRequest) (*user.UpdateUserPasswordByEmailResponse, error) {
	userData, err := c.userRepository.GetUserByEmail(req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &user.UpdateUserPasswordByEmailResponse{
				Status: false,
			}, errors.New("user not found")
		}
		return &user.UpdateUserPasswordByEmailResponse{
			Status: false,
		}, err
	}
	userData.Password = req.NewPassword
	err = c.userRepository.UpdateUser(userData.UserID, *userData)
	if err != nil {
		return &user.UpdateUserPasswordByEmailResponse{
			Status: false,
		}, err
	}

	return &user.UpdateUserPasswordByEmailResponse{
		Status: true,
	}, nil
}
