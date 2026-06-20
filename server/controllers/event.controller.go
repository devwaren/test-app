package controllers

import (
	"context"
	"log"
	"magic899-server/server/db"
	"magic899-server/server/helpers"
	"magic899-server/server/models"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func EventCollectionInit() *mongo.Collection {
	return db.GetCollection("magic899_db", "events")
}

// Get Events

func GetEvents(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	eventCollection := EventCollectionInit()

	var eventItems []models.Event

	cursor, err := eventCollection.Find(ctx, bson.M{})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch events"})
	}

	if err = cursor.All(ctx, &eventItems); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to decode events"})
	}

	// Convert `primitive.DateTime` to ISO8601 string format
	for i := range eventItems {
		eventItems[i].Created_at = primitive.NewDateTimeFromTime(time.Now())
		eventItems[i].Updated_at = primitive.NewDateTimeFromTime(time.Now())
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Events fetched successfully",
		"events":  eventItems,
	})
}

// Get Single Event By Id

func GetEvent(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	eventID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(eventID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid Event ID"})
	}

	// Initialize the collection dynamically
	eventCollection := EventCollectionInit()

	var event models.Event
	err = eventCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&event)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Event not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch event"})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Event fetched successfully", "event": event})
}

// Get Single Event By Title

func GetEventByTitle(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Retrieve the event title parameter from the URL
	eventTitle := c.Params("title")
	// URL decode and handle spaces
	decodedTitle, err := url.QueryUnescape(strings.ReplaceAll(eventTitle, "+", " "))
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid event title"})
	}

	// Normalize the event title by removing spaces and converting to lowercase
	normalizedEventTitle := helpers.NormalizeName(decodedTitle)

	// Initialize MongoDB collection
	eventCollection := EventCollectionInit()

	var event models.Event

	// Query MongoDB using a case-insensitive match for event_title
	err = eventCollection.FindOne(ctx, bson.M{
		"event_title": bson.M{"$regex": regexp.QuoteMeta(normalizedEventTitle), "$options": "i"},
	}).Decode(&event)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Event not found"})
		}
		log.Println("Error fetching concert:", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch event"})
	}

	// Return the concert details as JSON
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Event fetched successfully",
		"event":   event,
	})
}

// Create Event

func CreateEvent(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var event models.Event
	if err := c.BodyParser(&event); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	event.ID = primitive.NewObjectID()
	event.Created_at = primitive.NewDateTimeFromTime(time.Now())
	event.Updated_at = primitive.NewDateTimeFromTime(time.Now())

	// Initialize the collection dynamically
	eventCollection := EventCollectionInit()

	_, err := eventCollection.InsertOne(ctx, event)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create event"})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Event created successfully",
		"event":   event,
	})
}

// Update Event

func UpdateEvent(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	concertID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(concertID)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid Event ID"})
	}

	var updateData map[string]interface{}
	if err := c.BodyParser(&updateData); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Remove fields that should not be updated
	delete(updateData, "created_at")

	// Ensure `updated_at` is stored as MongoDB DateTime
	updateData["updated_at"] = primitive.NewDateTimeFromTime(time.Now())

	eventCollection := EventCollectionInit()

	// Update the concert document
	updateResult, err := eventCollection.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": updateData})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update event"})
	}

	if updateResult.MatchedCount == 0 {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Event not found"})
	}

	// Retrieve the updated document
	var updatedEvent models.Event
	err = eventCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&updatedEvent)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch updated Event"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Event updated successfully",
		"event":   updatedEvent,
	})
}

// Delete Event

func DeleteEvent(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	eventID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(eventID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid event ID"})
	}

	// Initialize the collection dynamically
	eventCollection := EventCollectionInit()

	// Delete the event
	_, err = eventCollection.DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete event"})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Event deleted successfully"})
}
