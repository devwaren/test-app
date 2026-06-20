package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type PollOption struct {
	Answer string `bson:"answer" json:"answer"`
	Votes  int    `bson:"votes" json:"votes"`
}

type Poll struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	PollName   string             `bson:"poll_name" json:"poll_name"`
	Question   string             `bson:"question" json:"question"`
	Options    []PollOption       `bson:"options" json:"options"`
	Created_At primitive.DateTime `bson:"created_at" json:"created_at"`
	Updated_At primitive.DateTime `bson:"updated_at" json:"updated_at"`
}
