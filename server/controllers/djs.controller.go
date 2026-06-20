package controllers

import (
	"context"
	"log"
	"magic899-server/server/db"
	"magic899-server/server/models"
	"net/http"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

/*

    DJ Controller for DJ Administration
	-----------------------------------
	1. GetAllDjs
	2. GetDj
	3. CreateDj
	4. UpdateDj
	5. DeleteDj
	-----------------------------------
	PATH: /api/v1/djs

*/

var collection *mongo.Collection

func DJCollection() {
	collection = db.GetCollection("magic899_db", "djs")
}

// GetDjs - Get all DJs
func GetDjs(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var djs []models.Dj
	cursor, err := collection.Find(ctx, bson.M{})
	if err != nil {
		log.Println("Error fetching DJs:", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch DJs"})
	}

	if err = cursor.All(ctx, &djs); err != nil {
		log.Println("Error decoding DJs:", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to decode DJs"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "All DJs fetched successfully", "djs": djs})
}

// GetDj - Get a single DJ by ID
func GetDj(c *fiber.Ctx) error {
	// Set a timeout for MongoDB operations
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Get the DJ ID from the request parameters
	djID := c.Params("id")

	// Convert the DJ ID from string to MongoDB ObjectID
	objectID, err := primitive.ObjectIDFromHex(djID)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid DJ ID"})
	}

	var dj models.Dj

	// Find the DJ in the MongoDB collection
	err = collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&dj)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "DJ not found"})
		}
		log.Println("Error fetching DJ:", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch DJ"})
	}

	// Respond with the found DJ
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "DJ fetched successfully", "dj": dj})
}

// GetDjByFirstName - Get a single DJ by first name
func GetDjByFirstName(c *fiber.Ctx) error {
	// Set a timeout for MongoDB operations
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Get the first name from the request parameters
	firstName := c.Params("firstName")

	var dj models.Dj

	// Find the DJ in the MongoDB collection by first name
	err := collection.FindOne(ctx, bson.M{"first_name": firstName}).Decode(&dj)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "DJ not found"})
		}
		log.Println("Error fetching DJ:", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch DJ"})
	}

	// Respond with the found DJ
	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "DJ fetched successfully", "dj": dj})
}

// CreateDj - Create a new DJ
func CreateDj(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if c.Accepts("multipart/form-data") == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request format"})
	}

	// Retrieve image file from the form
	file, err := c.FormFile("image")
	var filePath string
	if err == nil {
		// Ensure uploads directory exists
		if _, err := os.Stat("./uploads"); os.IsNotExist(err) {
			if err := os.Mkdir("./uploads", os.ModePerm); err != nil {
				return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create uploads directory"})
			}
		}

		// Save file
		filePath = "./uploads/" + file.Filename
		if err := c.SaveFile(file, filePath); err != nil {
			return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to save file"})
		}
	}

	// Parse the request body
	var dj models.Dj
	if err := c.BodyParser(&dj); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Assign uploaded image to DJ profile
	if filePath != "" {
		dj.Dj_profile = filePath
	}

	// Initialize metadata fields
	dj.ID = primitive.NewObjectID()
	dj.Created_at = primitive.NewDateTimeFromTime(time.Now())
	dj.Updated_at = dj.Created_at

	// Insert DJ into the database
	_, err = collection.InsertOne(ctx, dj)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create DJ"})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{"message": "DJ created successfully", "dj": dj})
}

// UpdateDj - Update an existing DJ
func UpdateDj(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	djID := c.Params("id")
	objectID, err := primitive.ObjectIDFromHex(djID)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid DJ ID"})
	}

	// Parse the request body
	var updatedData map[string]interface{}
	if err := c.BodyParser(&updatedData); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Update the `updated_at` field
	updatedData["updated_at"] = primitive.NewDateTimeFromTime(time.Now())

	// Perform the update
	update := bson.M{"$set": updatedData}
	_, err = collection.UpdateOne(ctx, bson.M{"_id": objectID}, update)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update DJ"})
	}

	// Fetch updated DJ
	var updatedDj models.Dj
	err = collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&updatedDj)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch updated DJ"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "DJ updated successfully", "dj": updatedDj})
}

// DeleteDj - Delete a DJ by ID
func DeleteDj(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	djID := c.Params("id")
	_, err := collection.DeleteOne(ctx, bson.M{"_id": djID})
	if err != nil {
		log.Println("Error deleting DJ:", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete DJ"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "DJ deleted successfully"})
}
