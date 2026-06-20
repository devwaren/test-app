package controllers

import (
	"context"
	"log"
	"magic899-server/server/db" // Adjust the import path to your db package
	"magic899-server/server/models"
	"net/http"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var validate = validator.New()

// SettingsCollectionInit initializes the settings collection from MongoDB
func SettingsCollectionInit() *mongo.Collection {
	return db.GetCollection("magic899_db", "settings")
}

// SetDefaultValues sets the default values for the settings if not set
func SetDefaultValues(setting *models.Setting) {
	// Set default values if the fields are empty or missing
	if setting.Zeno_url == "" {
		setting.Zeno_url = "https://default.url" // Default URL
	}

	if !setting.Enable.Show_votes {
		setting.Enable.Show_votes = true // Default to showing votes
	}

	if !setting.Enable.Weather {
		setting.Enable.Weather = true // Default to enabling weather
	}

	if !setting.Enable.Darkmode {
		setting.Enable.Darkmode = true // Default to dark mode enabled
	}

	if !setting.Enable.Particles {
		setting.Enable.Particles = true // Default to enabling particles
	}

	if setting.Vote_limit == 0 {
		setting.Vote_limit = 5 // Default to a vote limit of 5
	}

	if setting.Vote_cooldown == 0 {
		setting.Vote_cooldown = 30 // Default to a 30-second vote cooldown
	}
}

// GetSettings returns the settings
func GetSettings(c *fiber.Ctx) error {
	// Initialize the settings collection
	collection := SettingsCollectionInit()

	// Create a variable to store the fetched setting
	var setting models.Setting

	// Fetch the first document from the collection
	err := collection.FindOne(c.Context(), bson.D{}).Decode(&setting)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"message": "Settings not found",
			})
		}
		// Log the error and return a general error message
		log.Println("Error fetching settings:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to fetch settings",
			"error":   err.Error(),
		})
	}

	// Apply default values to the settings if any field is missing or empty
	SetDefaultValues(&setting)

	// Return the settings as JSON
	return c.JSON(fiber.Map{
		"message":  "Settings fetched successfully",
		"settings": setting,
	})
}

// CreateSettings creates a new settings document
func CreateSettings(c *fiber.Ctx) error {
	// Initialize the settings collection
	collection := db.GetCollection("magic899_db", "settings")

	// Parse the settings data from the request body
	var newSettings models.Setting
	if err := c.BodyParser(&newSettings); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request data format",
			"error":   err.Error(),
		})
	}

	// Set default values for missing fields
	SetDefaultValues(&newSettings)

	// Validate the settings after applying defaults
	if err := validate.Struct(newSettings); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Validation error",
			"error":   err.Error(),
		})
	}

	// Assign a new unique ID
	newSettings.ID = primitive.NewObjectID()

	// Insert the new settings document into the collection
	_, err := collection.InsertOne(c.Context(), newSettings)
	if err != nil {
		log.Println("Error creating settings:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create settings",
			"error":   err.Error(),
		})
	}

	// Return a success message with the newly created settings
	return c.JSON(fiber.Map{
		"message":  "Settings created successfully",
		"settings": newSettings,
	})
}

// Update Settings updates the settings

func UpdateSetting(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	settingsID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(settingsID)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid Settings ID"})
	}

	var updateData map[string]interface{}
	if err := c.BodyParser(&updateData); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Remove fields that should not be updated
	delete(updateData, "created_at")

	// Ensure `updated_at` is stored as MongoDB DateTime
	updateData["updated_at"] = primitive.NewDateTimeFromTime(time.Now())

	settingsCollection := SettingsCollectionInit()

	// Update the concert document
	updateResult, err := settingsCollection.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": updateData})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update settings"})
	}

	if updateResult.MatchedCount == 0 {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Settings not found"})
	}

	// Retrieve the updated document
	var updatedSetting models.Setting
	err = settingsCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&updatedSetting)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch updated Event"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Settings updated successfully",
		"setting": updatedSetting,
	})
}
