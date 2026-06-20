package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type AccessCode struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"_id,omitempty"`
	Code        string             `bson:"code" json:"code" validate:"required"`
	Role        string             `bson:"role" json:"role" validate:"required"`
	Permissions []string           `bson:"permissions" json:"permissions"`
	ExpiresAt   primitive.DateTime `bson:"expires_at" json:"expires_at"`
	CreatedAt   primitive.DateTime `bson:"created_at" json:"created_at"`
}
