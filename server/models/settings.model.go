package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type EnableOptions struct {
	Show_votes bool `json:"show_votes" bson:"show_votes" validate:"required"`
	Weather    bool `json:"weather" bson:"weather" validate:"required"`
	Darkmode   bool `json:"darkmode" bson:"darkmode" validate:"required"`
	Particles  bool `json:"particles" bson:"particles" validate:"required"`
}

type Setting struct {
	ID            primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	Zeno_url      string             `json:"zeno_url" bson:"zeno_url" validate:"required"`
	Enable        EnableOptions      `json:"enable" bson:"enable" validate:"required"`
	Vote_limit    int                `json:"vote_limit" bson:"vote_limit" validate:"required"`
	Vote_cooldown int                `json:"vote_cooldown" bson:"vote_cooldown" validate:"required"`
	Created_at    primitive.DateTime `json:"created_at,omitempty" bson:"created_at,omitempty"`
	Updated_at    primitive.DateTime `json:"updated_at,omitempty" bson:"updated_at,omitempty"`
}
