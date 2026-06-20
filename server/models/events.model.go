package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Event struct {
	ID               primitive.ObjectID `bson:"_id" json:"id"`
	Event_Title      string             `json:"event_title" validate:"required,min=2,max=100"`
	Event_Desc       []string           `json:"event_desc" validate:"required,min=2,max=100"`
	Event_day        string             `json:"event_day" validate:"required,min=2,max=100"`
	Event_time       string             `json:"event_time" validate:"required,min=2,max=100"`
	Hosted_by        string             `json:"hosted_by" validate:"required,min=2,max=100"`
	Event_Image      string             `json:"event_image"`
	Social_media     []string           `json:"social_media"`
	Event_Venue      string             `json:"event_venue"`
	Created_at       primitive.DateTime `json:"created_at"`
	Updated_at       primitive.DateTime `json:"updated_at"`
}
