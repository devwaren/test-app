package controllers

import (
	"context"
	"log"
	"magic899-server/server/db"
	"magic899-server/server/helpers"
	"magic899-server/server/models"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// AccessCodeCollectionInit initializes and returns the access_codes collection
func AccessCodeCollectionInit() *mongo.Collection {
	return db.GetCollection("magic899_db", "access_codes")
}

// GenerateAccessCodeEndpoint generates a new access code for a specific role and stores it in the database
func GenerateAccessCodeEndpoint(c *fiber.Ctx) error {
	// Parse the role from the request body
	type RequestBody struct {
		Role string `json:"role" validate:"required"`
	}
	var body RequestBody
	if err := c.BodyParser(&body); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request body",
		})
	}

	// Validate the role (you can add more role-specific validation if needed)
	if body.Role == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
			"message": "Role is required to generate an access code",
		})
	}

	// Generate a random 16-character access code
	accessCode := helpers.GenerateAccessCode(16)

	// Create a new access code model
	newAccessCode := models.AccessCode{
		Code:        accessCode,
		Permissions: []string{"register", "delete"},                                // Define which actions the code allows
		Role:        body.Role,                                                     // Set the specific role
		ExpiresAt:   primitive.NewDateTimeFromTime(time.Now().Add(24 * time.Hour)), // 24 hours expiration
		CreatedAt:   primitive.NewDateTimeFromTime(time.Now()),
	}

	// Initialize the collection
	accessCollection := AccessCodeCollectionInit()

	// Store the access code in the database
	_, err := accessCollection.InsertOne(context.Background(), newAccessCode)
	if err != nil {
		log.Println("Error storing access code:", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to store access code",
		})
	}

	// Return a success response with the generated access code
	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"message":    "Access code generated successfully",
		"role":       body.Role,
		"accessCode": accessCode,
	})
}
