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

// Initialize the ShoutBox collection
func ShoutBoxCollectionInit() *mongo.Collection {
	return db.GetCollection("magic899_db", "shoutbox")
}

// Get All ShoutBox Messages
func GetAllShoutBox(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	shoutboxCollection := ShoutBoxCollectionInit()

	var shoutboxItems []models.Shoutbox

	cursor, err := shoutboxCollection.Find(ctx, bson.M{})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch messages"})
	}

	if err = cursor.All(ctx, &shoutboxItems); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to decode messages"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message":    "Messages fetched successfully",
		"shoutboxes": shoutboxItems,
	})
}

// Get a Single ShoutBox Message by ID
func GetShoutBoxByID(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	messageID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(messageID)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid Message ID"})
	}

	shoutboxCollection := ShoutBoxCollectionInit()

	var message models.Shoutbox
	err = shoutboxCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&message)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Message not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch message"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Message fetched successfully", "shoutbox": message})
}

// Create a New ShoutBox Message
func CreateShoutBox(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var shoutbox models.Shoutbox
	if err := c.BodyParser(&shoutbox); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	shoutbox.ID = primitive.NewObjectID()
	shoutbox.Created_at = primitive.NewDateTimeFromTime(time.Now())
	shoutbox.Updated_at = primitive.NewDateTimeFromTime(time.Now())

	shoutboxCollection := ShoutBoxCollectionInit()

	_, err := shoutboxCollection.InsertOne(ctx, shoutbox)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create message"})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"message":  "Message created successfully",
		"shoutbox": shoutbox,
	})
}

// Update an Existing ShoutBox Message
func UpdateShoutBox(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	messageID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(messageID)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid Message ID"})
	}

	var updateData map[string]interface{}
	if err := c.BodyParser(&updateData); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	delete(updateData, "created_at")
	updateData["updated_at"] = primitive.NewDateTimeFromTime(time.Now())

	shoutboxCollection := ShoutBoxCollectionInit()

	updateResult, err := shoutboxCollection.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": updateData})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update message"})
	}

	if updateResult.MatchedCount == 0 {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Message not found"})
	}

	var updatedMessage models.Shoutbox
	err = shoutboxCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&updatedMessage)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch updated message"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message":  "Message updated successfully",
		"shoutbox": updatedMessage,
	})
}

// Delete a ShoutBox Message
func DeleteShoutBox(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	messageID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(messageID)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid Message ID"})
	}

	shoutboxCollection := ShoutBoxCollectionInit()

	_, err = shoutboxCollection.DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete message"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Message [" + messageID + "] deleted successfully"})
}
