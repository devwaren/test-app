package controllers

import (
	"context"
	"log"
	"magic899-server/server/db"
	"magic899-server/server/models"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// GuestCollectionInit initializes the guest collection

func GuestCollectionInit() *mongo.Collection {
	return db.GetCollection("magic899_db", "guests")
}

// GetGuests returns all guests

func GetGuests(c *fiber.Ctx) error {
	// Set up a timeout for the context
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
	defer cancel()

	// Initialize guest collection
	guestCollection := GuestCollectionInit()

	var guests []models.Guest

	// Query MongoDB for all guest documents
	cursor, err := guestCollection.Find(ctx, bson.M{})
	if err != nil {
		// Return an internal server error and log the issue
		log.Println("Error finding guests:", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch guests",
		})
	}
	// Ensure the cursor is closed properly
	defer cursor.Close(ctx)

	// Decode all documents into the guests slice
	if err = cursor.All(ctx, &guests); err != nil {
		log.Println("Error decoding guest documents:", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to decode guests data",
		})
	}

	// Return the fetched guests in a response
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Guests fetched successfully",
		"guests":  guests,
	})
}

// GetGuest returns a single guest by id

func GetGuest(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	eventID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(eventID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid Guest ID"})
	}

	// Initialize the collection dynamically
	guestCollection := GuestCollectionInit()

	var guest models.Guest
	err = guestCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&guest)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Guest not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch a guest"})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Guest fetched successfully", "guest": guest})
}

// Get Guest By only 1 latest near date now

func GetGuestByDate(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Initialize the guest collection
	guestCollection := GuestCollectionInit()

	// Get the current time
	now := time.Now()
	// Create a time range (last 24 hours)
	latestTime := now.Add(-24 * time.Hour)

	// Query for a guest from the last 24 hours
	var guest models.Guest
	err := guestCollection.FindOne(ctx, bson.M{
		"time": bson.M{"$gte": primitive.NewDateTimeFromTime(latestTime)},
	}).Decode(&guest)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Guest not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch a guest"})
	}

	// Return the fetched guest
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Guest fetched successfully", "guest": guest})
}

// Get latest Guest

func GetLatestGuest(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	guestCollection := GuestCollectionInit()

	var guest models.Guest
	opts := options.FindOne().SetSort(bson.D{{Key: "created_at", Value: -1}})
	err := guestCollection.FindOne(ctx, bson.M{}, opts).Decode(&guest)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Guest not found"})
		}
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Latest Guest Item fetched successfully", "guest": guest})
}

// Create Guest

func CreateGuest(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var guest models.Guest
	if err := c.BodyParser(&guest); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	guest.ID = primitive.NewObjectID()
	guest.Created_at = primitive.NewDateTimeFromTime(time.Now())
	guest.Updated_at = primitive.NewDateTimeFromTime(time.Now())

	// Initialize the collection dynamically
	guestCollection := GuestCollectionInit()

	_, err := guestCollection.InsertOne(ctx, guest)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create guest"})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Guest created successfully",
		"guest":   guest,
	})
}

// Update Guest

func UpdateGuest(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	guestID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(guestID)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid Guest ID"})
	}

	var updateData map[string]interface{}
	if err := c.BodyParser(&updateData); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Remove fields that should not be updated
	delete(updateData, "created_at")

	// Ensure `updated_at` is stored as MongoDB DateTime
	updateData["updated_at"] = primitive.NewDateTimeFromTime(time.Now())

	guestCollection := GuestCollectionInit()

	// Update the concert document
	updateResult, err := guestCollection.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": updateData})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update guest"})
	}

	if updateResult.MatchedCount == 0 {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Guest not found"})
	}

	// Retrieve the updated document
	var updatedGuest models.Guest
	err = guestCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&updatedGuest)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch updated Guest"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Guest updated successfully",
		"guest":   updatedGuest,
	})
}

// Delete Guest

func DeleteGuest(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	guestID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(guestID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid Guest ID"})
	}

	// Initialize the collection dynamically
	guestCollection := GuestCollectionInit()

	// Delete the event
	_, err = guestCollection.DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete guest"})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Guest deleted successfully"})
}
