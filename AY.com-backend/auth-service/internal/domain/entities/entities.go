package entities

import "time"

type RegisterRequest struct {
	Name           string    `json:"name"`
	Username       string    `json:"username"`
	Email          string    `json:"email"`
	Password       string    `json:"password"`
	Gender         string    `json:"gender"`
	ProfilePicture *string   `json:"profilepicture"`
	Banner         *string   `json:"banner"`
	Dob            time.Time `json:"dob"`
}
