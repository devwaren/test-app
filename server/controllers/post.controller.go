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
)

func PostCollectionInit() *mongo.Collection {
	return db.GetCollection("magic899_db", "posts")
}

func GetPosts(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	postsCollection := PostCollectionInit()

	var postsItems []models.Post

	cursor, err := postsCollection.Find(ctx, bson.M{})

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch posts"})
	}

	if err = cursor.All(ctx, &postsItems); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to decode posts"})
	}

	// Convert `primitive.DateTime` to ISO8601 string format
	for i := range postsItems {
		postsItems[i].Created_at = primitive.NewDateTimeFromTime(time.Now())
		postsItems[i].Updated_at = primitive.NewDateTimeFromTime(time.Now())
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Posts fetched successfully",
		"posts":   postsItems,
	})

}

func GetPost(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	postID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(postID)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid Post ID"})
	}

	postCollection := PostCollectionInit()

	var posts models.Post

	err = postCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&posts)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Post not found"})
		}
		log.Println("Error fetching Post:", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch Post"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Post fetched successfully", "post": posts})
}

func CreatePost(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var posts models.Post
	if err := c.BodyParser(&posts); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request body"})
	}

	posts.ID = primitive.NewObjectID()
	posts.Created_at = primitive.NewDateTimeFromTime(time.Now())
	posts.Updated_at = primitive.NewDateTimeFromTime(time.Now())

	postsCollection := PostCollectionInit()
	_, err := postsCollection.InsertOne(ctx, posts)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create posts"})
	}

	return c.Status(http.StatusCreated).JSON(fiber.Map{
		"message": "Post created successfully",
		"posts":   posts,
	})
}

// Update Posts

func UpdatePost(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Retrieve the posts ID from the URL parameters
	postID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(postID)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid Post ID"})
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

	// Initialize the posts collection
	postsCollection := PostCollectionInit()

	// Update the posts document in the database
	updateResult, err := postsCollection.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": updateData})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update posts"})
	}

	if updateResult.MatchedCount == 0 {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Concert not found"})
	}

	// Retrieve the updated posts document
	var updatedPost models.Post
	err = postsCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&updatedPost)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch updated posts"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Post updated successfully",
		"posts":   updatedPost,
	})
}

// Delete Posts

func DeletePost(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	postID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(postID)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid posts ID"})
	}

	postsCollection := PostCollectionInit()
	_, err = postsCollection.DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete posts"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Post deleted successfully"})
}
