package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Package struct {
	ID            primitive.ObjectID `json:"_id" bson:"_id"`
	Name          string             `json:"name" bson:"name"`
	Desc          []string           `json:"desc" bson:"desc"`
	Spotify_links []string           `json:"spotify_links" bson:"spotify_links"`
	Videos        []string           `json:"videos" bson:"videos"`
	Created_at    primitive.DateTime `json:"created_at" bson:"created_at"`
	Updated_at    primitive.DateTime `json:"updated_at" bson:"updated_at"`
}
