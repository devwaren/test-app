package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type RaffleEntry struct {
	ID                primitive.ObjectID `json:"id" bson:"_id"`
	Name              string             `json:"name" bson:"name"`
	Email             string             `json:"email" bson:"email"`
	Event             string             `json:"event" bson:"event"`
	Phone             string             `json:"phone" bson:"phone"`
	RaffleEntryTicket string             `json:"raffle_entry_ticket" bson:"raffle_entry_ticket"`
	EntryCount        int                `json:"entry_count" bson:"entry_count"`
	Win               bool               `json:"win" bson:"win"`
	Created_at        primitive.DateTime `json:"created_at" bson:"created_at"`
	Updated_at        primitive.DateTime `json:"updated_at" bson:"updated_at"`
}
