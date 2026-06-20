package controllers

import (
	"context"
	"log"
	"magic899-server/server/db"
	"magic899-server/server/models"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func ConcertCollectionInit() *mongo.Collection {
	return db.GetCollection("magic899_db", "concert")
}

// Get Concerts

func GetConcerts(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	concertCollection := ConcertCollectionInit()

	var concertItems []models.Concert

	cursor, err := concertCollection.Find(ctx, bson.M{})

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch concerts"})
	}

	if err = cursor.All(ctx, &concertItems); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to decode concerts"})
	}

	// Convert `primitive.DateTime` to ISO8601 string format
	for i := range concertItems {
		concertItems[i].Created_at = primitive.NewDateTimeFromTime(time.Now())
		concertItems[i].Updated_at = primitive.NewDateTimeFromTime(time.Now())
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message":  "Concerts fetched successfully",
		"concerts": concertItems,
	})

}

// Get Single Concert

func GetConcert(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	concertID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(concertID)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid concert ID"})
	}

	concertCollection := ConcertCollectionInit()

	var concert models.Concert

	err = concertCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&concert)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Concert not found"})
		}
		log.Println("Error fetching concert:", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch concert"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Concert fetched successfully", "concert": concert})
}

func GetLatestConcert(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	concertCollection := ConcertCollectionInit()

	var latestConcert models.Concert
	opts := options.FindOne().SetSort(bson.D{{Key: "created_at", Value: -1}})
	err := concertCollection.FindOne(ctx, bson.M{}, opts).Decode(&latestConcert)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Concert not found"})
		}
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Latest Concert Item fetched successfully", "concert": latestConcert})
}

// Get Single Concert by concert_name

func GetByConcertTitle(c *fiber.Ctx) error {
	// Get the concertName parameter from the URL
	concertName := c.Params("name")
	log.Println("movie", concertName)
	if concertName == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Movie name is required"})
	}

	// Remove spaces from the movie name in the request
	trimmedConcertName := strings.ReplaceAll(concertName, " ", "") // Remove all spaces from movieName

	// MongoDB query to match the movie name case-insensitively
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Initialize the collection dynamically
	concertCollection := ConcertCollectionInit()

	// Find the movie in the database, stripping spaces from the stored title field as well
	var concert models.Concert
	err := concertCollection.FindOne(ctx, bson.M{
		"$expr": bson.M{
			"$eq": []interface{}{
				bson.M{"$replaceAll": bson.M{"input": "$title", "find": " ", "replacement": ""}},
				trimmedConcertName, // Compare without spaces
			},
		},
	}).Decode(&concert)

	// If no concert is found, return a 404
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Concert not found"})
		}
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Error fetching movie"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Concert fetched successfully",
		"concert": concert,
	})
}

// Get Previous Concerts

func GetPreviousConcerts(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	concertCollection := ConcertCollectionInit()

	var concerts []models.Concert
	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})
	opts.SetSkip(1)
	cursor, err := concertCollection.Find(ctx, bson.M{}, opts)
	if err != nil {
		log.Fatal(err)
	}

	if err = cursor.All(ctx, &concerts); err != nil {
		log.Fatal(err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message":  "Previous Concerts fetched successfully",
		"concerts": concerts,
	})
}

// Create Concert

func CreateConcert(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var concert models.Concert
	if err := c.BodyParser(&concert); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	concert.ID = primitive.NewObjectID()
	concert.Created_at = primitive.NewDateTimeFromTime(time.Now())
	concert.Updated_at = primitive.NewDateTimeFromTime(time.Now())

	concertCollection := ConcertCollectionInit()
	_, err := concertCollection.InsertOne(ctx, concert)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create concert"})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"message": "Concert created successfully",
		"concert": concert,
	})
}

// Update Concert

func UpdateConcert(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Retrieve the concert ID from the URL parameters
	concertID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(concertID)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid Concert ID"})
	}

	// Parse the request body into a map
	var updateData map[string]interface{}
	if err := c.BodyParser(&updateData); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Remove fields that should not be updated
	delete(updateData, "created_at")

	// Ensure the `updated_at` field is included and set to the current time
	updateData["updated_at"] = primitive.NewDateTimeFromTime(time.Now())

	// Initialize the concert collection
	concertCollection := ConcertCollectionInit()

	// Update the concert document in the database
	updateResult, err := concertCollection.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": updateData})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update concert"})
	}

	if updateResult.MatchedCount == 0 {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Concert not found"})
	}

	// Retrieve the updated concert document
	var updatedConcert models.Concert
	err = concertCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&updatedConcert)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch updated concert"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Concert updated successfully",
		"concert": updatedConcert,
	})
}

// Delete Concert

func DeleteConcert(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	concertID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(concertID)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid concert ID"})
	}

	concertCollection := ConcertCollectionInit()
	_, err = concertCollection.DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete concert"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Concert deleted successfully"})
}
