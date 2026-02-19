package service

import (
	"context"
	"errors"
	"log"
	"github.com/banking-superapp/rm-service/model"
	"github.com/banking-superapp/rm-service/repository"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var ErrNoRM = errors.New("no RM assigned")
var ErrUnauthorized = errors.New("unauthorized")

type RMService interface {
	GetRMProfile(ctx context.Context, userID string) (*model.RMProfile, error)
	InitiateCall(ctx context.Context, userID string, req *model.InitiateCallRequest) error
	SendWhatsApp(ctx context.Context, userID string, req *model.WhatsAppRequest) error
	BookAppointment(ctx context.Context, userID string, req *model.BookAppointmentRequest) (*model.Appointment, error)
	GetAppointments(ctx context.Context, userID string) ([]model.Appointment, error)
}

type rmService struct {
	rmRepo          repository.RMProfileRepo
	appointmentRepo repository.AppointmentRepo
	interactionRepo repository.InteractionRepo
}

func NewRMService(rr repository.RMProfileRepo, ar repository.AppointmentRepo, ir repository.InteractionRepo) RMService {
	return &rmService{rr, ar, ir}
}

func (s *rmService) GetRMProfile(ctx context.Context, userID string) (*model.RMProfile, error) {
	oid, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return nil, ErrUnauthorized
	}
	rm, err := s.rmRepo.FindByUserID(ctx, oid)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			// Return a default RM profile
			return &model.RMProfile{
				UserID:      oid,
				RMName:      "Customer Service Team",
				RMMobile:    "1800-XXX-XXXX",
				RMEmail:     "support@digitalbank.in",
				Branch:      "Central",
				Designation: "Customer Relationship Manager",
				IsAvailable: true,
			}, nil
		}
		return nil, err
	}
	return rm, nil
}

func (s *rmService) InitiateCall(ctx context.Context, userID string, req *model.InitiateCallRequest) error {
	oid, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return ErrUnauthorized
	}
	rm, _ := s.rmRepo.FindByUserID(ctx, oid)
	rmID := bson.NewObjectID()
	if rm != nil {
		rmID = rm.RMID
	}

	// In production: initiate click-to-call via telephony API
	log.Printf("[RM CALL] Initiating call for user %s to %s", userID, req.CallbackNumber)

	_ = s.interactionRepo.Create(ctx, &model.Interaction{
		UserID:  oid,
		RMID:    rmID,
		Type:    "call",
		Summary: "Call initiated to " + req.CallbackNumber,
	})
	return nil
}

func (s *rmService) SendWhatsApp(ctx context.Context, userID string, req *model.WhatsAppRequest) error {
	oid, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return ErrUnauthorized
	}
	rm, _ := s.rmRepo.FindByUserID(ctx, oid)
	rmID := bson.NewObjectID()
	if rm != nil {
		rmID = rm.RMID
	}

	// In production: send WhatsApp via Twilio/Meta Business API
	log.Printf("[WHATSAPP] Message from user %s: %s", userID, req.Message)

	_ = s.interactionRepo.Create(ctx, &model.Interaction{
		UserID:  oid,
		RMID:    rmID,
		Type:    "whatsapp",
		Summary: req.Message,
	})
	return nil
}

func (s *rmService) BookAppointment(ctx context.Context, userID string, req *model.BookAppointmentRequest) (*model.Appointment, error) {
	oid, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return nil, ErrUnauthorized
	}

	rm, _ := s.rmRepo.FindByUserID(ctx, oid)
	rmID := bson.NewObjectID()
	if rm != nil {
		rmID = rm.RMID
	}

	appointment := &model.Appointment{
		UserID:      oid,
		RMID:        rmID,
		Type:        req.Type,
		Purpose:     req.Purpose,
		ScheduledAt: req.ScheduledAt,
		Status:      "pending",
		Notes:       req.Notes,
	}

	if err := s.appointmentRepo.Create(ctx, appointment); err != nil {
		return nil, err
	}
	return appointment, nil
}

func (s *rmService) GetAppointments(ctx context.Context, userID string) ([]model.Appointment, error) {
	oid, err := bson.ObjectIDFromHex(userID)
	if err != nil {
		return nil, ErrUnauthorized
	}
	return s.appointmentRepo.FindByUserID(ctx, oid)
}
