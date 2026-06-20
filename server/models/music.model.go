package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Music struct {
	ID          primitive.ObjectID `json:"id" bson:"_id"`
	Music_image string             `json:"music_image"`
	Title       string             `json:"title"`
	Artist      []string           `json:"artist"`
	Album       string             `json:"album"`
	Votes       int                `json:"votes"`
	Music_type  string             `json:"music_type"`
	Music_url   string             `json:"music_url"`
	Created_at  primitive.DateTime `json:"created_at"`
	Updated_at  primitive.DateTime `json:"updated_at"`
}
