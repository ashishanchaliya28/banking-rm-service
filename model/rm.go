package model

import (
	"time"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type RMProfile struct {
	ID           bson.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID       bson.ObjectID `bson:"user_id" json:"user_id"`
	RMID         bson.ObjectID `bson:"rm_id" json:"rm_id"`
	RMName       string        `bson:"rm_name" json:"rm_name"`
	RMEmail      string        `bson:"rm_email" json:"rm_email"`
	RMMobile     string        `bson:"rm_mobile" json:"rm_mobile"`
	RMPhoto      string        `bson:"rm_photo" json:"rm_photo"`
	Branch       string        `bson:"branch" json:"branch"`
	Designation  string        `bson:"designation" json:"designation"`
	IsAvailable  bool          `bson:"is_available" json:"is_available"`
	AssignedAt   time.Time     `bson:"assigned_at" json:"assigned_at"`
}

type Appointment struct {
	ID          bson.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID      bson.ObjectID `bson:"user_id" json:"user_id"`
	RMID        bson.ObjectID `bson:"rm_id" json:"rm_id"`
	Type        string        `bson:"type" json:"type"` // call | video | branch
	Purpose     string        `bson:"purpose" json:"purpose"`
	ScheduledAt time.Time     `bson:"scheduled_at" json:"scheduled_at"`
	Status      string        `bson:"status" json:"status"` // pending | confirmed | completed | cancelled
	Notes       string        `bson:"notes,omitempty" json:"notes,omitempty"`
	CreatedAt   time.Time     `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time     `bson:"updated_at" json:"updated_at"`
}

type Interaction struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID    bson.ObjectID `bson:"user_id" json:"user_id"`
	RMID      bson.ObjectID `bson:"rm_id" json:"rm_id"`
	Type      string        `bson:"type" json:"type"` // call | whatsapp | email
	Summary   string        `bson:"summary" json:"summary"`
	CreatedAt time.Time     `bson:"created_at" json:"created_at"`
}

type BookAppointmentRequest struct {
	Type        string    `json:"type"`
	Purpose     string    `json:"purpose"`
	ScheduledAt time.Time `json:"scheduled_at"`
	Notes       string    `json:"notes"`
}

type InitiateCallRequest struct {
	CallbackNumber string `json:"callback_number"`
}

type WhatsAppRequest struct {
	Message string `json:"message"`
}
