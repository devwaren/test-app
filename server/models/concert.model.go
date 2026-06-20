package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Concert struct {
	ID            primitive.ObjectID `bson:"_id" json:"id"`
	Title         string             `json:"title" validate:"required,min=2,max=100"`
	Details       []string           `json:"details" validate:"required,min=2,max=100"`
	Day           string             `json:"day" validate:"required,min=2,max=100"`
	Time          string             `json:"time" validate:"required,min=2,max=100"`
	Video_url     string             `json:"video_url"`
	Image         string             `json:"image"`
	Social_media  []string           `json:"social_media"`
	Venue         string             `json:"venue"`
	Band          []string           `json:"band"`
	Gallery       []string           `json:"gallery"`
	Reference     []string           `json:"reference"`
	SM_ticket_url []string           `json:"sm_ticket_url"`
	Sponsors      []string           `json:"sponsors"`
	Created_at    primitive.DateTime `json:"created_at"`
	Updated_at    primitive.DateTime `json:"updated_at"`
}
