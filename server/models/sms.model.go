package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type SMS struct {
	ID      primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Phone   string             `json:"phone"`
	Name    string             `json:"name"`
	Email   string             `json:"email"`
	Message string             `json:"message"`
	Status  string             `json:"status" eq:"pending|sent|failed"`
}
