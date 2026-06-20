package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Image struct

type ImageUpload struct {
	ID        primitive.ObjectID `bson:"_id" json:"id"`
	Name      string             `json:"name"`
	CreatedAt time.Time          `json:"created_at"`
	UpdatedAt time.Time          `json:"updated_at"`
}
