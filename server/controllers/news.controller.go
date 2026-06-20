package controllers

import (
	"context"
	"log"
	"magic899-server/server/db"
	"magic899-server/server/helpers"
	"magic899-server/server/models"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

/*

    News Controller for News Posts
	-----------------------------------
	1. Get All Posts
	2. Get a Post
	3. Create a Post
	4. Update a Post
	5. Delete a Post
	-----------------------------------
	PATH: /api/v1/news

*/

func NewsCollectionInit() *mongo.Collection {
	return db.GetCollection("magic899_db", "news")
}

// GetNews - Get all news items
func GetNews(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	newsCollection := NewsCollectionInit()

	var news []models.News
	cursor, err := newsCollection.Find(ctx, bson.M{})
	if err != nil {
		log.Fatal(err)
	}

	if err = cursor.All(ctx, &news); err != nil {
		log.Fatal(err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "News fetched successfully", "news": news})
}

// GetNewsItem - Get a single news item by ID
func GetNewsItem(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	newsID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(newsID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid News ID"})
	}

	// Initialize the collection dynamically
	newsCollection := NewsCollectionInit()

	var news models.News
	err = newsCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&news)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "News not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch news item"})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "News item fetched successfully", "news": news})
}

// GetNewsByTitle - Get a single news item by title

func GetNewsByTitle(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	newsTitle := c.Params("title")
	// URL decode and handle spaces
	decodedTitle, err := url.QueryUnescape(strings.ReplaceAll(newsTitle, "+", " "))
	if err != nil {
		log.Println("Error decoding title:", err)
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid title"})
	}

	// Normalize the news title by removing spaces and converting to lowercase
	normalizedNewsTitle := helpers.NormalizeName(decodedTitle)

	// Initialize the collection dynamically
	newsCollection := NewsCollectionInit()

	var news models.News
	err = newsCollection.FindOne(ctx, bson.M{"title": normalizedNewsTitle}).Decode(&news)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "News item not found"})
		}
		log.Println("Error fetching news:", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch news"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "News fetched successfully", "news": news})
}

// CreateNewsItem - Create a new news item
func CreateNewsItem(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Parse the incoming JSON body
	var news models.News
	if err := c.BodyParser(&news); err != nil {
		log.Println("Error parsing request body:", err)
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Validate required fields
	if news.Title == "" || news.Writer == "" || news.Category == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Title, Writer, and Category are required fields"})
	}

	// Assign ObjectID and timestamps
	news.ID = primitive.NewObjectID()
	news.Created_at = primitive.NewDateTimeFromTime(time.Now())
	news.Updated_at = primitive.NewDateTimeFromTime(time.Now())

	// Insert into MongoDB
	newsCollection := NewsCollectionInit()
	result, err := newsCollection.InsertOne(ctx, news)
	if err != nil {
		log.Println("Error inserting news:", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create news item"})
	}

	log.Println("News created with ID:", result.InsertedID)

	// Respond with the created news
	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"message": "News created successfully",
		"news":    news,
	})
}

// UpdateNewsItem - Update an existing news item
func UpdateNewsItem(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	newsID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(newsID)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid News ID"})
	}

	var updateData map[string]interface{}
	if err := c.BodyParser(&updateData); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Remove fields that should not be updated
	delete(updateData, "created_at")

	// Ensure `updated_at` is stored as MongoDB DateTime
	updateData["updated_at"] = primitive.NewDateTimeFromTime(time.Now())

	newsCollection := NewsCollectionInit()

	// Update the concert document
	updateResult, err := newsCollection.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": updateData})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update news item"})
	}

	if updateResult.MatchedCount == 0 {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "News item not found"})
	}

	// Retrieve the updated document
	var updatedNews models.News
	err = newsCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&updatedNews)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch updated News item"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "News Item updated successfully",
		"news":    updatedNews,
	})
}

// DeleteNewsItem - Delete a news item by ID
func DeleteNews(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	newsID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(newsID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid News ID"})
	}

	// Initialize the collection dynamically
	newsCollection := NewsCollectionInit()

	// Delete the event
	_, err = newsCollection.DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete News Item"})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "News deleted successfully"})
}
