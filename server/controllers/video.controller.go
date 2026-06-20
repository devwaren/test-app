package controllers

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

// UploadVideoHandler handles video uploads
func UploadVideoHandler(c *fiber.Ctx) error {
	// Get the uploaded file
	file, err := c.FormFile("file") // Ensure the frontend uses "file" as the key
	if err != nil {
		fmt.Println("Error retrieving file:", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Failed to retrieve file"})
	}

	// Validate file extension
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !isVideoFile(ext) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid file type. Only MP4, AVI, and MOV are allowed.",
		})
	}

	// Define uploads directory
	uploadsDir := "./server/uploads"
	if err := os.MkdirAll(uploadsDir+"/videos/", os.ModePerm); err != nil {
		fmt.Println("Error creating uploads directory:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create uploads directory"})
	}

	// Generate a unique file name
	fileName := fmt.Sprintf("%s_%s", time.Now().Format("20060102_150405"), file.Filename)
	filePath := filepath.Join(uploadsDir, fileName)

	// Save the file to the server
	if err := c.SaveFile(file, filePath); err != nil {
		fmt.Println("Error saving file:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to save file"})
	}

	// Generate video URL
	fileURL := generateFileURL(fileName)

	// Respond with the video details
	return c.JSON(fiber.Map{
		"message":   "Video uploaded successfully",
		"file_url":  fileURL,
		"file_name": fileName,
	})
}

// GetAllVideosHandler lists all uploaded videos
func GetAllVideosHandler(c *fiber.Ctx) error {
	uploadsDir := "./server/uploads"

	// Read all files in the uploads directory
	files, err := os.ReadDir(uploadsDir + "/videos")
	if err != nil {
		fmt.Println("Error reading uploads directory:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to read upload directory"})
	}

	// Collect all valid video URLs
	var videoURLs []string
	for _, file := range files {
		if !file.IsDir() && isVideoFile(strings.ToLower(filepath.Ext(file.Name()))) {
			videoURLs = append(videoURLs, generateFileURL(file.Name()))
		}
	}

	return c.JSON(videoURLs)
}

func GetVideoHandler(c *fiber.Ctx) error {
	// Get the filename from the URL parameters
	filename := c.Params("filename")

	// Prevent path traversal attacks
	if strings.Contains(filename, "..") {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid file path",
		})
	}

	// Define the upload directory
	uploadDir := "./server/uploads/videos"
	filePath := filepath.Join(uploadDir, filename)

	// Validate the file extension
	validExtensions := map[string]bool{
		".mp4": true,
		".avi": true,
		".mov": true,
	}

	if !validExtensions[filepath.Ext(filename)] {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid file type. Only MP4, AVI, and MOV files can be served.",
		})
	}

	// Check if the file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "File not found",
		})
	}

	// Set content headers based on the file type
	contentType := "application/octet-stream" // Default content type
	switch filepath.Ext(filename) {
	case ".mp4":
		contentType = "video/mp4"
	case ".avi":
		contentType = "video/x-msvideo"
	case ".mov":
		contentType = "video/quicktime"
	}

	c.Set("Content-Disposition", fmt.Sprintf("inline; filename=\"%s\"", filename))
	c.Set("Content-Type", contentType)
	return c.SendFile(filePath) // Serve the video file
}

// isVideoFile checks if a file has a valid video extension
func isVideoFile(ext string) bool {
	switch ext {
	case ".mp4", ".avi", ".mov":
		return true
	default:
		return false
	}
}

// generateFileURL generates the appropriate file URL based on the environment
func generateFileURL(fileName string) string {
	if os.Getenv("ENV") == "production" {
		return fmt.Sprintf("/uploads/videos/%s", fileName)
	}
	return fileName
}
