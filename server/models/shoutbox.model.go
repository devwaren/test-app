package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Shoutbox struct
type Shoutbox struct {
	ID                    primitive.ObjectID `json:"_id,omitempty" bson:"_id,omitempty"`
	Name                  string             `json:"name" bson:"name" binding:"required"`
	School_name           string             `json:"school_name" bson:"school_name" binding:"required"`
	Organization_position string             `json:"organization_position" bson:"organization_position" binding:"required"`
	Contact_number        string             `json:"contact_number" bson:"contact_number" binding:"required"`
	School_telephone      string             `json:"school_telephone" bson:"school_telephone" binding:"required"`
	Organization          string             `json:"organization" bson:"organization" binding:"required"`
	Event_Title           string             `json:"event_title" bson:"event_title" binding:"required"`
	Event_Date            string             `json:"event_date" bson:"event_date" binding:"required"`
	Radio_Spiel           string             `json:"radio_spiel" bson:"radio_spiel" binding:"required"`
	Created_at            primitive.DateTime `json:"created_at"`
	Updated_at            primitive.DateTime `json:"updated_at"`
}
