package controller

import email "github.com/RyeT7/WEB-RU-242/email-service/pb"

type EmailGRPCHandler struct {
	email.UnimplementedEmailServiceServer
}
