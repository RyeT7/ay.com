package entities

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	UserID         uuid.UUID      `json:"userid" binding:"required"`
	Name           string         `json:"name" binding:"required"`
	Username       string         `json:"username" binding:"required"`
	Email          string         `json:"email" binding:"required"`
	Password       string         `json:"password" binding:"required"`
	Gender         string         `json:"gender" binding:"required"`
	ProfilePicture string         `json:"profile_picture" binding:"required"`
	Banner         string         `json:"banner" binding:"required"`
	Dob            time.Time      `json:"dob" binding:"required"`
	LastLoginAt    time.Time      `json:"last_login_at" binding:"required"`
	CreatedAt      time.Time      `json:"created_at" binding:"required"`
	UpdatedAt      time.Time      `json:"updated_at" binding:"required"`
	DeletedAt      gorm.DeletedAt `json:"deleted_at" binding:"required"`
}

type GetUserRequest struct {
	UserID uuid.UUID `json:"userid" binding:"required"`
}

type GetUserResponse struct {
	User   User `json:"user" binding:"required"`
	Status bool `json:"status" binding:"required"`
}

type CreateUserRequest struct {
	Name                      string     `json:"name" binding:"required"`
	Username                  string     `json:"username" binding:"required"`
	Email                     string     `json:"email" binding:"required"`
	Password                  string     `json:"password" binding:"required"`
	Gender                    string     `json:"gender" binding:"required"`
	ProfilePicture            []byte     `json:"profile_picture" binding:"required"`
	ProfilePictureContentType *string    `json:"profile_picture_content_type"`
	Banner                    []byte     `json:"banner" binding:"required"`
	BannerContentType         *string    `json:"banner_content_type"`
	Dob                       *time.Time `json:"dob" binding:"required"`
}

type CreateUserResponse struct {
	Status bool `json:"status" binding:"required"`
}

type CheckEmailRequest struct {
	Email string `json:"email" binding:"required"`
}

type CheckEmailResponse struct {
	Status    bool `json:"status" binding:"required"`
	Available bool `json:"available" binding:"required"`
}

type CheckUsernameRequest struct {
	Username string `json:"username" binding:"required"`
}

type CheckUsernameResponse struct {
	Status    bool `json:"status" binding:"required"`
	Available bool `json:"available" binding:"required"`
}

type UpdateGoogleUserRequest struct {
	UserID                    uuid.UUID `json:"userid" binding:"required"`
	Username                  string    `json:"username" binding:"required"`
	Gender                    string    `json:"gender" binding:"required"`
	ProfilePicture            []byte    `json:"profile_picture"`
	ProfilePictureContentType *string   `json:"profile_picture_content_type"`
	Banner                    []byte    `json:"banner"`
	BannerContentType         *string   `json:"banner_content_type"`
	Dob                       string    `json:"dob" binding:"required"`
	SecurityQuestion          string    `json:"security_question" binding:"required"`
	SecurityAnswer            string    `json:"security_answer" binding:"required"`
}

type UpdateGoogleUserResponse struct {
	Status bool `json:"status" binding:"required"`
}

type UserProfile struct {
	Name           string `json:"name"`
	Username       string `json:"username"`
	ProfilePicture string `json:"profilePicture"`
	IsVerified     bool   `json:"isVerified"`
	IsBlocked      bool   `json:"isBlocked"`
	IsPrivate      bool   `json:"isPrivate"`
}

type GetAllUserProfilesRequest struct {
	BySearch                 bool   `json:"bySearch"`
	Query                    string `json:"query"`
	ByProvidedIds            bool   `json:"byProvidedIds"`
	HasLimit                 bool   `json:"hasLimit"`
	Limit                    int    `json:"limit"`
	OrderDescBy              string `json:"orderDescBy"`
	OrderAscBy               string `json:"orderAscBy"`
	ByPage                   bool   `json:"byPage"`
	Page                     int    `json:"page"`
	IncludeUser              bool   `json:"includeUser"`
	IncludeNotAllowedUserIds bool   `json:"includeNotAllowedUserIds"`
}

type CreatePremiumRequestRequest struct {
	IdentityCardNumber string `json:"identityCardNumber" binding:"required"`
	VerificationReason string `json:"verificationReason" binding:"required"`
	FacePhoto          []byte `json:"facePhoto" binding:"required"`
	FacePhotoType      string `json:"facePhotoType" binding:"required"`
}

type CreatePremiumRequestResponse struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type GetUserPremiumStatusResponse struct {
	Status              bool `json:"status"`
	IsPremium           bool `json:"isPremium"`
	PendingVerification bool `json:"pendingVerification"`
}

type PremiumRequestItem struct {
	RequestId              string `json:"requestId"`
	UserID                 string `json:"userID"`
	UserName               string `json:"userName"`
	UserUsername           string `json:"userUsername"`
	UserProfilePicture     string `json:"userProfilePicture"`
	EncryptedNICN          string `json:"encryptedNICN"`
	DecryptedNICN          string `json:"decryptedNICN"`
	Reason                 string `json:"reason"`
	FaceVerificationPicURL string `json:"faceVerificationPicURL"`
	Status                 string `json:"status"`
	CreatedAt              string `json:"createdAt"`
	UpdatedAt              string `json:"updatedAt"`
}

type GetAllPendingPremiumRequestsResponse struct {
	Status   bool                 `json:"status"`
	Requests []PremiumRequestItem `json:"requests"`
}

type ApprovePremiumRequestRequest struct {
	RequestId string `json:"requestId" binding:"required"`
}

type ApprovePremiumRequestResponse struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type RejectPremiumRequestRequest struct {
	RequestId string `json:"requestId" binding:"required"`
}

type RejectPremiumRequestResponse struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
}

type GetSecurityQuestionRequest struct {
	Email string `json:"email" binding:"required"`
}

type GetSecurityQuestionResponse struct {
	Status           bool   `json:"status"`
	SecurityQuestion string `json:"securityQuestion"`
	SecurityAnswer   string `json:"securityAnswer"`
}

type UpdatePasswordByEmailRequest struct {
	Email       string `json:"email" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required"`
}

type UpdatePasswordByEmailResponse struct {
	Status bool `json:"status"`
}
