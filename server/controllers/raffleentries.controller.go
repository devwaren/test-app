package controllers

import (
	"context"
	"magic899-server/server/db"
	"magic899-server/server/models"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func RaffleEntriesCollectionInit() *mongo.Collection {
	return db.GetCollection("magic899_db", "raffleentries")
}

// Get All Raffle Entries

func GetRaffleEntries(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	raffleEntriesCollection := RaffleEntriesCollectionInit()

	var raffleItems []models.RaffleEntry

	cursor, err := raffleEntriesCollection.Find(ctx, bson.M{})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch raffle entries"})
	}

	if err = cursor.All(ctx, &raffleItems); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to decode raffle entries"})
	}

	// Convert `primitive.DateTime` to ISO8601 string format
	for i := range raffleItems {
		raffleItems[i].Created_at = primitive.NewDateTimeFromTime(time.Now())
		raffleItems[i].Updated_at = primitive.NewDateTimeFromTime(time.Now())
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message":        "Raffle Entries fetched successfully",
		"raffle_entries": raffleItems,
	})
}

// Get Single Raffle By Id

func GetRaffleEntry(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	eventID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(eventID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid Raffle ID"})
	}

	// Initialize the collection dynamically
	raffleEntriesCollection := RaffleEntriesCollectionInit()

	var raffle models.RaffleEntry
	err = raffleEntriesCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&raffle)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Raffle not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch event"})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Raffle fetched successfully", "raffle_entry": raffle})
}

// Create Raffle Entry

// Create Raffle Entry
func CreateRaffleEntry(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	raffleEntriesCollection := RaffleEntriesCollectionInit()

	// Parse request body into the RaffleEntry model
	var raffle models.RaffleEntry
	if err := c.BodyParser(&raffle); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Validate required fields
	if raffle.RaffleEntryTicket == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "raffle_entry_ticket is required"})
	}
	if raffle.Email == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "email is required"})
	}

	// Check if `raffle_entry_ticket` is unique
	ticketFilter := bson.M{"raffle_entry_ticket": raffle.RaffleEntryTicket}
	ticketCount, err := raffleEntriesCollection.CountDocuments(ctx, ticketFilter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to validate raffle entry ticket"})
	}
	if ticketCount > 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "raffle_entry_ticket already exists"})
	}

	// Check if `email` is unique
	emailFilter := bson.M{"email": raffle.Email}
	emailCount, err := raffleEntriesCollection.CountDocuments(ctx, emailFilter)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to validate email"})
	}
	if emailCount > 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "email already exists"})
	}

	// Add additional metadata
	raffle.ID = primitive.NewObjectID()
	raffle.Created_at = primitive.NewDateTimeFromTime(time.Now())
	raffle.Updated_at = primitive.NewDateTimeFromTime(time.Now())

	// Insert the new raffle entry into the database
	_, err = raffleEntriesCollection.InsertOne(ctx, raffle)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create raffle entry"})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message":      "Raffle Entry created successfully",
		"raffle_entry": raffle,
	})
}

// Update Raffle Entry

func UpdateRaffleEntry(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	raffleID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(raffleID)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid Raffle Entry ID"})
	}

	var updateData map[string]interface{}
	if err := c.BodyParser(&updateData); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Remove fields that should not be updated
	delete(updateData, "created_at")

	// Ensure `updated_at` is stored as MongoDB DateTime
	updateData["updated_at"] = primitive.NewDateTimeFromTime(time.Now())

	raffleEntriesCollection := RaffleEntriesCollectionInit()

	// Update the raffle document
	updateResult, err := raffleEntriesCollection.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": updateData})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update raffle entry"})
	}

	if updateResult.MatchedCount == 0 {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Event not found"})
	}

	// Retrieve the updated document
	var updatedRaffleEntry models.RaffleEntry
	err = raffleEntriesCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&updatedRaffleEntry)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch updated raffle entry"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message":      "Raffle Entry updated successfully",
		"raffle_entry": updatedRaffleEntry,
	})
}

// Delete Raffle Entry

func DeleteRaffleEntry(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	raffleID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(raffleID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid Raffle ID"})
	}

	// Initialize the collection dynamically
	raffleEntriesCollection := RaffleEntriesCollectionInit()

	// Delete raffle document
	_, err = raffleEntriesCollection.DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete raffle entry"})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Raffle Entry  deleted successfully"})
}
