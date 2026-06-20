package controllers

import (
	"context"
	"fmt"
	"log"
	"magic899-server/server/db"
	"magic899-server/server/models"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func MoviesCollectionInit() *mongo.Collection {
	return db.GetCollection("magic899_db", "movies")
}

// Get All Movies

func GetMovies(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	moviesCollection := MoviesCollectionInit()

	var movies []models.Movies
	cursor, err := moviesCollection.Find(ctx, bson.M{})
	if err != nil {
		log.Fatal(err)
	}

	if err = cursor.All(ctx, &movies); err != nil {
		log.Fatal(err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Movies fetched successfully", "movies": movies})
}

// Get Single Movie

func GetMovie(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	movieID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(movieID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid Movie ID"})
	}

	// Initialize the collection dynamically
	moviesCollection := MoviesCollectionInit()

	var movie models.Movies
	err = moviesCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&movie)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Movie not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch a movie"})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Movie Item fetched successfully", "movie": movie})
}

// Get a Movie by Name

// GetByMovieName retrieves a movie by its name, ignoring spaces and case sensitivity.
func GetByMovieName(c *fiber.Ctx) error {
	// Get the movieName parameter from the URL
	movieName := c.Params("name")
	log.Println("movie", movieName)
	if movieName == "" {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Movie name is required"})
	}

	// Remove spaces from the movie name in the request
	trimmedMovieName := strings.ReplaceAll(movieName, " ", "") // Remove all spaces from movieName

	// MongoDB query to match the movie name case-insensitively
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Initialize the collection dynamically
	moviesCollection := MoviesCollectionInit()

	// Find the movie in the database, stripping spaces from the stored title field as well
	var movie models.Movies
	err := moviesCollection.FindOne(ctx, bson.M{
		"$expr": bson.M{
			"$eq": []interface{}{
				bson.M{"$replaceAll": bson.M{"input": "$title", "find": " ", "replacement": ""}},
				trimmedMovieName, // Compare without spaces
			},
		},
	}).Decode(&movie)

	// If no movie is found, return a 404
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Movie not found"})
		}
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Error fetching movie"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Movie fetched successfully",
		"movie":   movie,
	})
}

// Get a Movie the latest near date now

func GetLatestMovie(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	moviesCollection := MoviesCollectionInit()

	var movie models.Movies
	opts := options.FindOne().SetSort(bson.D{{Key: "created_at", Value: -1}})
	err := moviesCollection.FindOne(ctx, bson.M{}, opts).Decode(&movie)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Movie not found"})
		}
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Movie Item fetched successfully", "movie": movie})
}

// All previous movies without the latest one by release date

func GetPreviousMovies(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	moviesCollection := MoviesCollectionInit()

	var movies []models.Movies
	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})
	opts.SetSkip(1)
	cursor, err := moviesCollection.Find(ctx, bson.M{}, opts)
	if err != nil {
		log.Fatal(err)
	}

	if err = cursor.All(ctx, &movies); err != nil {
		log.Fatal(err)
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Movies fetched successfully", "movies": movies})
}

// Create Movie

func CreateMovie(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var movie models.Movies
	if err := c.BodyParser(&movie); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	movie.ID = primitive.NewObjectID()
	movie.Created_at = primitive.NewDateTimeFromTime(time.Now())
	movie.Updated_at = primitive.NewDateTimeFromTime(time.Now())

	// Initialize the collection dynamically
	movieCollection := MoviesCollectionInit()

	_, err := movieCollection.InsertOne(ctx, movie)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create movie"})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Movie Item created successfully",
		"movie":   movie,
	})
}

// Update Movie

func UpdateMovie(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	movieID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(movieID)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid Movie ID"})
	}

	var updateData map[string]interface{}
	if err := c.BodyParser(&updateData); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Remove fields that should not be updated
	delete(updateData, "created_at")

	// Ensure `updated_at` is stored as MongoDB DateTime
	updateData["updated_at"] = primitive.NewDateTimeFromTime(time.Now())

	movieCollection := MoviesCollectionInit()

	// Update the concert document
	updateResult, err := movieCollection.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": updateData})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update movie"})
	}

	if updateResult.MatchedCount == 0 {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Movie not found"})
	}

	// Retrieve the updated document
	var updatedMovie models.Movies
	err = movieCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&updatedMovie)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch updated Guest"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Movie Item updated successfully",
		"movie":   updatedMovie,
	})
}

func DeleteMovie(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	movieID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(movieID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid movie ID"})
	}

	// Initialize the collection dynamically
	movieCollection := MoviesCollectionInit()

	// Delete the movie
	_, err = movieCollection.DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete movie"})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Movie deleted successfully"})
}

// Play Movie

func GetMovieHandler(c *fiber.Ctx) error {
	// Get the filename from the URL parameters
	filename := c.Params("filename")

	// Prevent path traversal attacks
	if strings.Contains(filename, "..") {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid file path",
		})
	}

	// Define the upload directory
	uploadDir := "./server/uploads"
	filePath := filepath.Join(uploadDir, filename)

	// Validate the file extension
	if filepath.Ext(filename) != ".mp4" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid file type. Only MP4 files can be served.",
		})
	}

	// Check if the file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "File not found",
		})
	}

	// Specify content headers and serve the MP3 file
	c.Set("Content-Disposition", fmt.Sprintf("inline; filename=\"%s\"", filename))
	c.Set("Content-Type", "audio/mp4")
	return c.SendFile(filePath) // Serve the MP4 file
}
