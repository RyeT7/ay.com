package entities

import "time"

type OTP struct {
	Email string `json:"email" binding:"required"`
	OTP   string `json:"otp" biding:"required"`
}

var (
	OTPExpiryTime = 5 * time.Minute
)
