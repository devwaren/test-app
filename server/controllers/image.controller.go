package controllers

import (
	"os"
	"path/filepath"

	"github.com/gofiber/fiber/v2"
)

// UploadImageHandler handles image uploads
func UploadImageHandler(c *fiber.Ctx) error {

	// Get file from request
	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "fail",
			"message": err.Error(),
		})
	}

	// Save file
	err = c.SaveFile(file, "./server/uploads/images/"+file.Filename)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "fail",
			"message": err.Error(),
		})
	}

	// Return success with file name
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":    "success",
		"message":   "File uploaded successfully",
		"file_name": file.Filename,
	})
}

// GetImageHandler serves an image from the uploads directory
func GetImageHandler(c *fiber.Ctx) error {

	// Get filename from request parameters
	filename := c.Params("filename")

	// Sanitize filename to prevent path traversal
	// We assume files are stored inside the 'uploads' directory
	filePath := filepath.Join("./server/uploads/images", filename)

	// Ensure the file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"status":  "fail",
			"message": "File not found",
		})
	}

	// Serve the file
	return c.SendFile(filePath)
}
