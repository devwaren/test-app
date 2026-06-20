package models

import "go.mongodb.org/mongo-driver/bson/primitive"

// Guest represents a guest model with time-related fields
type Guest struct {
	ID         primitive.ObjectID `bson:"_id" json:"id"`
	Name       string             `json:"name"`
	Image      string             `json:"image"`
	Profile    *string            `json:"profile,omitempty"`
	Details    []string           `json:"details"`
	Time       string             `json:"time"`
	Day        string             `json:"day"`
	Hosted_by  string             `json:"hosted_by"`
	Created_at primitive.DateTime `json:"created_at"`
	Updated_at primitive.DateTime `json:"updated_at"`
}
