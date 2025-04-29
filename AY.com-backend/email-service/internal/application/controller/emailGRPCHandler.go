package controller

import (
	"context"

	"github.com/RyeT7/WEB-RU-242/email-service/internal/domain/services"
	email "github.com/RyeT7/WEB-RU-242/email-service/pb"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type EmailGRPCHandler struct {
	emailService services.EmailService
	email.UnimplementedEmailServiceServer
}

func NewEmailGRPCHandler(grpc *grpc.Server, emailService services.EmailService) {
	gRPCHandler := &EmailGRPCHandler{
		emailService: emailService,
	}

	email.RegisterEmailServiceServer(grpc, gRPCHandler)
}

func (h *EmailGRPCHandler) SendMessage(ctx context.Context, req *email.SendEmailRequest) (*email.SendEmailResponse, error) {
	err := h.emailService.SendEmail(
		req.Recipient,
		req.Subject,
		req.Content,
	)

	if err != nil {
		return &email.SendEmailResponse{
			Status: false,
			Time:   nil,
		}, err
	}

	return &email.SendEmailResponse{
		Status: true,
		Time:   timestamppb.Now(),
	}, nil
}
