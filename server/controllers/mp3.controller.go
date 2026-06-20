package controllers

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

// UploadMp3Handler handles MP3 file uploads
func UploadMp3Handler(c *fiber.Ctx) error {
	// Parse the multipart form
	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Failed to retrieve file",
		})
	}

	// Validate the file type
	if !strings.HasSuffix(strings.ToLower(file.Filename), ".mp3") {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid file type. Only MP3 files are allowed.",
		})
	}

	// Define the upload directory
	uploadDir := "./server/uploads/music"
	if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
		if err = os.MkdirAll(uploadDir, os.ModePerm); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Failed to create upload directory",
			})
		}
	}

	// Generate a unique hashed file name
	timestamp := time.Now().UnixNano()
	hash := sha256.New()
	hash.Write([]byte(file.Filename + strconv.FormatInt(timestamp, 10)))
	hashedName := hex.EncodeToString(hash.Sum(nil)) + ".mp3"

	// Save the file to the server with the hashed name
	filePath := filepath.Join(uploadDir, hashedName)
	if err := c.SaveFile(file, filePath); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to save file",
		})
	}

	// Return a success response with the file URL
	fileURL := hashedName
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "File uploaded successfully",
		"file":    file.Filename,
		"url":     fileURL,
	})
}

// GetSongHandler streams the MP3 file for playback
func GetSongHandler(c *fiber.Ctx) error {
	// Get the filename from the URL parameters
	filename := c.Params("filename")

	// Prevent path traversal attacks
	if strings.Contains(filename, "..") {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid file path",
		})
	}

	// Define the upload directory
	uploadDir := "./server/uploads/music"
	filePath := filepath.Join(uploadDir, filename)

	// Validate the file extension
	if filepath.Ext(filename) != ".mp3" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid file type. Only MP3 files can be served.",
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
	c.Set("Content-Type", "audio/mpeg")
	return c.SendFile(filePath) // Serve the MP3 file
}
