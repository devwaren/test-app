package controllers

import (
	"context"
	"magic899-server/server/db"
	"magic899-server/server/models"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var showCollection *mongo.Collection

func ShowsCollectionInit() {
	showCollection = db.GetCollection("magic899_db", "shows")
}

// Get all Shows
func GetShows(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := showCollection.Find(ctx, bson.M{})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Unable to fetch shows"})
	}
	defer cursor.Close(ctx)

	var shows []models.Shows
	for cursor.Next(ctx) {
		var show models.Shows
		if err := cursor.Decode(&show); err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "Error decoding shows"})
		}
		shows = append(shows, show)
	}

	if err := cursor.Err(); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Error reading cursor"})
	}

	return c.Status(200).JSON(fiber.Map{
		"message": "Shows fetched successfully",
		"shows":   shows,
	})
}

// Get a Show
func GetShow(c *fiber.Ctx) error {
	id := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid ID"})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var show models.Shows
	err = showCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&show)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Show not found"})
	}

	return c.Status(200).JSON(show)
}

// Fetch magic videos using show_name with robust matching
func GetMagicVideosByShowName(c *fiber.Ctx) error {
	// Get the showName parameter
	showName := c.Params("showName")
	if showName == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Show name is required"})
	}

	// Normalize the input show name
	normalizedShowName := strings.ToLower(strings.ReplaceAll(showName, " ", ""))

	// MongoDB query to match show_name (case-insensitive, space-insensitive)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Find matching show in the "shows" collection
	var show models.Shows
	err := showCollection.FindOne(ctx, bson.M{
		"$expr": bson.M{
			"$eq": []interface{}{
				bson.M{"$toLower": bson.M{"$replaceAll": bson.M{"input": "$show_name", "find": " ", "replacement": ""}}},
				normalizedShowName,
			},
		},
	}).Decode(&show)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(404).JSON(fiber.Map{"error": "Show not found"})
		}
		return c.Status(500).JSON(fiber.Map{"error": "Error fetching show"})
	}

	// Find related magic videos in the "magic_videos" collection
	var magicVideos []models.MagicVideos
	cursor, err := MagicVideosCollectionInit().Find(ctx, bson.M{
		"$expr": bson.M{
			"$eq": []interface{}{
				bson.M{"$toLower": bson.M{"$replaceAll": bson.M{"input": "$show_name", "find": " ", "replacement": ""}}},
				normalizedShowName,
			},
		},
	})

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Error fetching magic videos"})
	}
	defer cursor.Close(ctx)

	// Decode the cursor into the magicVideos slice
	if err := cursor.All(ctx, &magicVideos); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Error decoding magic videos"})
	}

	// Return the result
	return c.Status(200).JSON(fiber.Map{
		"show":         show,
		"magic_videos": magicVideos,
	})
}

func GetByShowName(c *fiber.Ctx) error {
	// Get the showName parameter from the URL
	showName := c.Params("showName")
	if showName == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Show name is required"})
	}

	// Remove spaces from the show name in the request
	trimmedShowName := strings.ReplaceAll(showName, " ", "") // Remove all spaces from showName

	// MongoDB query to match the show name case-insensitively
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Find the show in the database, stripping spaces from the stored show_name field as well
	var show models.Shows
	err := showCollection.FindOne(ctx, bson.M{
		"$expr": bson.M{
			"$eq": []interface{}{
				bson.M{"$replaceAll": bson.M{"input": "$show_name", "find": " ", "replacement": ""}},
				trimmedShowName, // Compare without spaces
			},
		},
	}).Decode(&show)

	// If no show is found, return a 404
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(404).JSON(fiber.Map{"error": "Show not found"})
		}
		return c.Status(500).JSON(fiber.Map{"error": "Error fetching show"})
	}

	return c.Status(200).JSON(show)
}

// Get show_name from another collection from magic_videos

// Create a Show
func CreateShow(c *fiber.Ctx) error {
	var show models.Shows

	if err := c.BodyParser(&show); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Validate Show_desc
	if len(show.Desc) == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "Show_desc cannot be empty"})
	}

	show.ID = primitive.NewObjectID()
	show.Created_at = primitive.NewDateTimeFromTime(time.Now())
	show.Updated_at = show.Created_at

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := showCollection.InsertOne(ctx, show)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Error creating show"})
	}

	return c.Status(201).JSON(show)
}

// Update a Show
func UpdateShow(c *fiber.Ctx) error {
	id := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid ID"})
	}

	// Parse the request body into a generic map
	var updateData map[string]interface{}
	if err := c.BodyParser(&updateData); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Convert string dates to primitive.DateTime if necessary
	if createdAtStr, ok := updateData["created_at"].(string); ok {
		createdAt, err := time.Parse(time.RFC3339, createdAtStr)
		if err == nil {
			updateData["created_at"] = primitive.NewDateTimeFromTime(createdAt)
		} else {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid created_at date format"})
		}
	}

	if updatedAtStr, ok := updateData["updated_at"].(string); ok {
		updatedAt, err := time.Parse(time.RFC3339, updatedAtStr)
		if err == nil {
			updateData["updated_at"] = primitive.NewDateTimeFromTime(updatedAt)
		} else {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid updated_at date format"})
		}
	}

	// Validate and process Show_desc if present
	if desc, ok := updateData["show_desc"].([]interface{}); ok {
		var showDesc []string
		for _, d := range desc {
			if str, valid := d.(string); valid {
				showDesc = append(showDesc, str)
			} else {
				return c.Status(400).JSON(fiber.Map{"error": "Invalid Show_desc format"})
			}
		}
		updateData["show_desc"] = showDesc
	}

	// Add the updated_at field if not passed as part of the request
	if _, ok := updateData["updated_at"]; !ok {
		updateData["updated_at"] = primitive.NewDateTimeFromTime(time.Now())
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	filter := bson.M{"_id": objID}
	update := bson.M{"$set": updateData} // Only update the provided fields

	_, err = showCollection.UpdateOne(ctx, filter, update)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Error updating show"})
	}

	return c.Status(200).JSON(fiber.Map{"message": "Show updated successfully"})
}

// Delete a Show
func DeleteShow(c *fiber.Ctx) error {
	id := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid ID"})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err = showCollection.DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Error deleting show"})
	}

	return c.Status(200).JSON(fiber.Map{"message": "Show deleted successfully"})
}
