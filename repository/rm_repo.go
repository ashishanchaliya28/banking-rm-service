package repository

import (
	"context"
	"time"
	"github.com/banking-superapp/rm-service/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type RMProfileRepo interface {
	FindByUserID(ctx context.Context, userID bson.ObjectID) (*model.RMProfile, error)
	Upsert(ctx context.Context, rm *model.RMProfile) error
}

type AppointmentRepo interface {
	Create(ctx context.Context, a *model.Appointment) error
	FindByUserID(ctx context.Context, userID bson.ObjectID) ([]model.Appointment, error)
}

type InteractionRepo interface {
	Create(ctx context.Context, i *model.Interaction) error
}

type rmProfileRepo struct{ col *mongo.Collection }
type appointmentRepo struct{ col *mongo.Collection }
type interactionRepo struct{ col *mongo.Collection }

func NewRMProfileRepo(db *mongo.Database) RMProfileRepo     { return &rmProfileRepo{col: db.Collection("rm_profiles")} }
func NewAppointmentRepo(db *mongo.Database) AppointmentRepo { return &appointmentRepo{col: db.Collection("appointments")} }
func NewInteractionRepo(db *mongo.Database) InteractionRepo { return &interactionRepo{col: db.Collection("interactions")} }

func (r *rmProfileRepo) FindByUserID(ctx context.Context, userID bson.ObjectID) (*model.RMProfile, error) {
	var rm model.RMProfile
	err := r.col.FindOne(ctx, bson.M{"user_id": userID}).Decode(&rm)
	if err != nil {
		return nil, err
	}
	return &rm, nil
}

func (r *rmProfileRepo) Upsert(ctx context.Context, rm *model.RMProfile) error {
	_, err := r.col.UpdateOne(ctx,
		bson.M{"user_id": rm.UserID},
		bson.M{"$set": rm},
		&mongo.UpdateOptions{Upsert: boolPtr(true)},
	)
	return err
}

func (r *appointmentRepo) Create(ctx context.Context, a *model.Appointment) error {
	a.CreatedAt = time.Now()
	a.UpdatedAt = time.Now()
	_, err := r.col.InsertOne(ctx, a)
	return err
}

func (r *appointmentRepo) FindByUserID(ctx context.Context, userID bson.ObjectID) ([]model.Appointment, error) {
	cursor, err := r.col.Find(ctx, bson.M{"user_id": userID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var appointments []model.Appointment
	cursor.All(ctx, &appointments)
	return appointments, nil
}

func (r *interactionRepo) Create(ctx context.Context, i *model.Interaction) error {
	i.CreatedAt = time.Now()
	_, err := r.col.InsertOne(ctx, i)
	return err
}

func boolPtr(b bool) *bool { return &b }
