package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Mailer struct {
	ID            primitive.ObjectID `json:"_id,omitempty" bson:"_id,omitempty"`
	Email         string             `json:"email" bson:"email"`
	Name          *string            `json:"name" bson:"name"`
	Contact_name  *string            `json:"contact_name" bson:"contact_name"`
	Date_of_birth *string            `json:"date_of_birth" bson:"date_of_birth"`
	School        *string            `json:"school" bson:"school"`
	Work          *string            `json:"work" bson:"work"`
	Subject       string             `json:"subject" bson:"subject"`
	Created_at    string             `json:"created_at" bson:"created_at"`
	Updated_at    string             `json:"updated_at" bson:"updated_at"`
}
