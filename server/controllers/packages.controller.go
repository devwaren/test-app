package controllers

import (
	"context"
	"magic899-server/server/db"
	"magic899-server/server/models"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func PackageCollectionInit() *mongo.Collection {
	return db.GetCollection("magic899_db", "packages")
}

// GetPackages - Get all packages
func GetPackages(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	packageCollection := PackageCollectionInit()

	var packageItems []models.Package

	cursor, err := packageCollection.Find(ctx, bson.M{})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch packages"})
	}

	if err = cursor.All(ctx, &packageItems); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to decode packages"})
	}

	// Convert `primitive.DateTime` to ISO8601 string format
	for i := range packageItems {
		packageItems[i].Created_at = primitive.NewDateTimeFromTime(time.Now())
		packageItems[i].Updated_at = primitive.NewDateTimeFromTime(time.Now())
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message":  "Packages fetched successfully",
		"packages": packageItems,
	})
}

// Get Single Package By Id

func GetPackageById(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	packageID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(packageID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid Package ID"})
	}

	// Initialize the collection dynamically
	packageCollection := PackageCollectionInit()

	var packages models.Package
	err = packageCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&packages)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Package not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch Package"})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Package [" + packages.Name + "] fetched successfully", "package": packages})
}

// Get Single Package By Name

func GetPackageByName(c *fiber.Ctx) error {
	// Get the showName parameter from the URL
	packageName := c.Params("packageName")
	if packageName == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Package name is required"})
	}

	// Remove spaces from the show name in the request
	trimmedPackageName := strings.ReplaceAll(packageName, " ", "") // Remove all spaces from Package Name

	// MongoDB query to match the show name case-insensitively
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Initialize the collection dynamically
	packagesCollection := PackageCollectionInit()
	// Find the show in the database, stripping spaces from the stored show_name field as well
	var packages models.Package
	err := packagesCollection.FindOne(ctx, bson.M{
		"$expr": bson.M{
			"$eq": []interface{}{
				bson.M{"$replaceAll": bson.M{"input": "$name", "find": " ", "replacement": ""}},
				trimmedPackageName, // Compare without spaces
			},
		},
	}).Decode(&packages)

	// If no package is found, return a 404
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(404).JSON(fiber.Map{"error": "package not found"})
		}
		return c.Status(500).JSON(fiber.Map{"error": "Error fetching package"})
	}

	return c.Status(200).JSON(packages)
}

// Update a package

func UpdatePackage(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	packageID := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(packageID)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid Package ID"})
	}

	var updateData map[string]interface{}
	if err := c.BodyParser(&updateData); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Remove fields that should not be updated
	delete(updateData, "created_at")

	// Ensure `updated_at` is stored as MongoDB DateTime
	updateData["updated_at"] = primitive.NewDateTimeFromTime(time.Now())

	packagesCollection := PackageCollectionInit()

	// Update the concert document
	updateResult, err := packagesCollection.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": updateData})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update package"})
	}

	if updateResult.MatchedCount == 0 {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "Package not found"})
	}

	// Retrieve the updated document
	var updatedPackage models.Package
	err = packagesCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&updatedPackage)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch updated Package"})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Package [" + updatedPackage.Name + "] updated successfully",
		"package": updatedPackage,
	})
}

// Delete a package

func DeletePackage(c *fiber.Ctx) error {
	id := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid Package ID"})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	packagesCollection := PackageCollectionInit()

	_, err = packagesCollection.DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete package"})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "Package [" + id + "] deleted successfully"})
}
