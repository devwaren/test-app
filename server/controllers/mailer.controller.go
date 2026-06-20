package controllers

import (
	"fmt"
	"magic899-server/server/db"
	"magic899-server/server/helpers"
	"magic899-server/server/models"
	"net/smtp"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/mongo"
)

func MailerCollectionInit() *mongo.Collection {
	return db.GetCollection("magic899_db", "mailer")
}

func SendAutoReplyController(c *fiber.Ctx) error {
	// Get the mailer collection using MailerCollectionInit
	collection := MailerCollectionInit()

	// Define the request structure to capture the email input
	type Request struct {
		Email string `json:"email"`
	}

	// Parse the request body into the Request struct
	var req Request
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).SendString("Invalid request body")
	}

	// Sender data
	from := "magicfreshgroove@gmail.com"
	fromName := "The Fresh Groove Talent" // Sender name
	password := "ykmk wfnw ewev gsmt"

	// Receiver email address (dynamic recipient from the request)
	to := []string{req.Email}

	// SMTP server configuration
	smtpHost := "smtp.gmail.com"
	smtpPort := "587"

	// Set up authentication information.
	auth := smtp.PlainAuth("", from, password, smtpHost)

	// Create the email content
	subject := "Notification: The Fresh Groove Online Talent Search"
	helpersReq := helpers.Request{
		Email: req.Email,
	}
	body := helpers.Template(helpersReq)

	// Setting the From header with the sender's name
	message := []byte("MIME-version: 1.0;\nContent-Type: text/html; charset=\"UTF-8\";\nFrom: \"" + fromName + "\" <" + from + ">\nSubject: " + subject + "\n\n" + body)

	// Send email
	err := smtp.SendMail(smtpHost+":"+smtpPort, auth, from, to, message)
	if err != nil {
		fmt.Println("Error sending email:", err)
		return c.Status(500).SendString("Failed to send email")
	}

	// Save email to MongoDB
	now := time.Now().Format(time.RFC3339)
	mailer := models.Mailer{
		Email:      req.Email,
		Subject:    subject,
		Created_at: now,
		Updated_at: now,
	}

	_, err = collection.InsertOne(c.Context(), mailer)
	if err != nil {
		fmt.Println("Error saving to MongoDB:", err)
		return c.Status(500).SendString("Failed to save email")
	}

	// Return a success response
	return c.SendString("Auto reply email sent and saved successfully!")
}
