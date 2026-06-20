package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Shows struct {
	ID           primitive.ObjectID `bson:"_id" json:"id"`
	Name         *string            `json:"name" validate:"required,min=2,max=100"`
	Hosts        *[]string          `json:"hosts" validate:"required,min=2,max=100"`
	Desc         []string           `json:"desc" validate:"required,min=2,max=100"`
	Day          *string            `json:"day" validate:"required,min=2,max=100"`
	Time         *string            `json:"time" validate:"required,min=2,max=100"`
	Image        string             `json:"image"`
	Logo         string             `json:"logo"`
	Social_media []string           `json:"social_media"`
	Is_active    bool               `json:"is_active"`
	Created_at   primitive.DateTime `json:"created_at"`
	Updated_at   primitive.DateTime `json:"updated_at"`
}
