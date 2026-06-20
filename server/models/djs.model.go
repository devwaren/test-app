package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Dj struct {
	ID              primitive.ObjectID `bson:"_id" json:"id"`
	First_name      string             `json:"first_name" validate:"required,min=2,max=100"`
	Last_name       string             `json:"last_name" validate:"required,min=2,max=100"`
	Email           string             `json:"email" validate:"required,email"`
	Password        *string            `json:"password" validate:"required,min=6"`
	Phone           *string            `json:"phone" validate:"required,min=10"`
	Desc            []string           `json:"desc" validate:"required,min=10"`
	Social_media    []string           `json:"social_media"`
	Day             string             `json:"day"`
	Time            string             `json:"time"`
	Dj_profile      string             `json:"dj_profile"`
	Dj_display_name *string            `json:"dj_display_name"`
	Is_active       bool               `json:"is_active"`
	Created_at      primitive.DateTime `json:"created_at"`
	Updated_at      primitive.DateTime `json:"updated_at"`
}
