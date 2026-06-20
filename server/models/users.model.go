package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type Users struct {
	ID                  primitive.ObjectID `json:"_id,omitempty" bson:"_id,omitempty"`
	Unique_id           string             `json:"unique_id" bson:"unique_id"`
	Username            string             `json:"username" bson:"username"`
	First_name          *string            `json:"first_name" bson:"first_name"`
	Last_name           *string            `json:"last_name" bson:"last_name"`
	Email               *string            `json:"email" bson:"email"`
	Password            string             `json:"password" bson:"password"`
	Phone               string             `json:"phone" bson:"phone"`
	Social_media        []string           `json:"social_media" bson:"social_media"`
	User_profile        string             `json:"user_profile" bson:"user_profile"`
	Client_id           string             `json:"client_id" bson:"client_id"`
	Client_secret       string             `json:"client_secret" bson:"client_secret"`
	Magic_ancestral_key string             `json:"magic_ancestral_key" bson:"magic_ancestral_key"`
	Cover_photo         string             `json:"cover_photo" bson:"cover_photo"`
	Bio                 string             `json:"bio" bson:"bio"`
	Role                string             `json:"role" bson:"role"`
	Is_active           bool               `json:"is_active" bson:"is_active"`
	Created_at          primitive.DateTime `json:"created_at" bson:"created_at"`
	Updated_at          primitive.DateTime `json:"updated_at" bson:"updated_at"`
}

type UserNoPass struct {
	ID           primitive.ObjectID `json:"_id,omitempty" bson:"_id,omitempty"`
	Unique_id    string             `json:"unique_id" bson:"unique_id"`
	Social_media []string           `json:"social_media" bson:"social_media"`
	Username     string             `json:"username" bson:"username"`
	First_name   *string            `json:"first_name" bson:"first_name"`
	Last_name    *string            `json:"last_name" bson:"last_name"`
	Email        *string            `json:"email" bson:"email"`
	Phone        string             `json:"phone" bson:"phone"`
	User_profile string             `json:"user_profile" bson:"user_profile"`
	Cover_photo  string             `json:"cover_photo" bson:"cover_photo"`
	Bio          string             `json:"bio" bson:"bio"`
	Role         string             `json:"role" bson:"role"`
}
