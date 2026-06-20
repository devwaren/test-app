package controllers

import (
	"context"
	"magic899-server/server/db"
	"magic899-server/server/models"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func RequestSongCollectionInit() *mongo.Collection {
	return db.GetCollection("magic899_db", "requestedsongs")
}

// GetAllRequestSongs returns all request songs

func GetAllRequestSongs(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	requestSongCollection := RequestSongCollectionInit()

	var requestSongItems []models.Track

	cursor, err := requestSongCollection.Find(ctx, bson.M{})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch Requested Songs"})
	}

	if err = cursor.All(ctx, &requestSongItems); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to decode Requested Songs"})
	}

	// Convert `primitive.DateTime` to ISO8601 string format
	for i := range requestSongItems {
		requestSongItems[i].Created_at = primitive.NewDateTimeFromTime(time.Now())
		requestSongItems[i].Updated_at = primitive.NewDateTimeFromTime(time.Now())
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Requested Songs fetched successfully",
		"songs":   requestSongItems,
	})
}

// GetRequestSong - Get a specific RequestSong by ID
func GetRequestSong(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	requestSongID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(requestSongID)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid Requested Song ID"})
	}

	// Initialize the collection dynamically
	requestSongCollection := RequestSongCollectionInit()

	var requestSong models.Track
	err = requestSongCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&requestSong)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Requested Song not found"})
		}
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch Requested Song"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Requested Song fetched successfully", "song": requestSong})
}

// CreateRequestSong - Create a new RequestSong

func CreateRequestSong(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var requestSong models.Track
	if err := c.BodyParser(&requestSong); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	requestSong.ID = primitive.NewObjectID()
	requestSong.Created_at = primitive.NewDateTimeFromTime(time.Now())
	requestSong.Updated_at = primitive.NewDateTimeFromTime(time.Now())

	// Initialize the collection dynamically
	requestSongCollection := RequestSongCollectionInit()

	_, err := requestSongCollection.InsertOne(ctx, requestSong)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create Requested Song"})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Requested Song created successfully",
		"song":    requestSong,
	})
}

// UpdateRequestSong - Update an existing RequestSong

// UpdateRequestSong - Update an existing RequestSong by Song Name
func UpdateRequestSong(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Get the songName parameter from the URL
	songName := c.Params("name")
	if songName == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Song name is required"})
	}

	// Remove spaces from the song name in the request
	trimmedSongName := strings.ReplaceAll(songName, " ", "") // Remove all spaces from songName

	// Parse the request body for the fields to update
	var updateData map[string]interface{}
	if err := c.BodyParser(&updateData); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Ensure `album.id` is handled properly when updating the song
	if albumID, ok := updateData["album"]; ok {
		// Check if the album ID is valid
		if albumMap, valid := albumID.(map[string]interface{}); valid {
			if _, exists := albumMap["id"]; !exists {
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Album ID is required when updating"})
			}
		}
	}

	// Remove fields that should not be updated
	delete(updateData, "created_at")

	// Ensure `updated_at` is stored as MongoDB DateTime
	updateData["updated_at"] = primitive.NewDateTimeFromTime(time.Now())

	// Initialize the collection dynamically
	requestSongCollection := RequestSongCollectionInit()

	// Find the song by name (removing spaces for comparison)
	var requestSong models.Track
	err := requestSongCollection.FindOne(ctx, bson.M{
		"$expr": bson.M{
			"$eq": []interface{}{
				bson.M{"$replaceAll": bson.M{"input": "$name", "find": " ", "replacement": ""}}, // Remove spaces from name field
				trimmedSongName, // Compare without spaces
			},
		},
	}).Decode(&requestSong)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Requested Song not found"})
		}
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch Requested Song"})
	}

	// Now update the song
	updateResult, err := requestSongCollection.UpdateOne(ctx, bson.M{"_id": requestSong.ID}, bson.M{"$set": updateData})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update Requested Song"})
	}

	if updateResult.MatchedCount == 0 {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Requested Song not found"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Requested Song updated successfully",
		"song":    updateData,
	})
}


// DeleteRequestSong - Delete a specific RequestSong by ID

func DeleteRequestSong(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	requestSongID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(requestSongID)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid Requested Song ID"})
	}

	// Initialize the collection dynamically
	requestSongCollection := RequestSongCollectionInit()

	// Delete the RequestSong document
	_, err = requestSongCollection.DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete Requested Song"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Requested Song deleted successfully"})
}
