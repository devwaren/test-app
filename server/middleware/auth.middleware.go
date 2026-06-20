package middleware

import (
	"context"
	"errors"
	"magic899-server/server/db"
	"magic899-server/server/models"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

// ValidateAccessCode checks if the given access code is valid and not expired
func ValidateAccessCode(code string) (bool, error) {
	// Create a context with a timeout for the database query
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Fetch the access code document from the collection
	collection := db.GetCollection("magic899_db", "access_codes")
	var accessCode models.AccessCode // Assuming models.AccessCode exists with fields: Code and ExpiresAt

	// Query the database to find the access code
	err := collection.FindOne(ctx, bson.M{"code": code}).Decode(&accessCode)
	if err != nil {
		return false, errors.New("access code not found")
	}

	// Validate the expiration time (assuming ExpiresAt is a UNIX timestamp in seconds)
	if time.Now().Unix() >= accessCode.ExpiresAt.Time().Unix() {
		return false, errors.New("access code expired")
	}

	// Access code is valid
	return true, nil
}
