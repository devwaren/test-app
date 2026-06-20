package controllers

import (
	"fmt"
	"magic899-server/server/db"
	"magic899-server/server/models"
	"net/smtp"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func ShoutboxMailer() *mongo.Collection {
	return db.GetCollection("magic899_db", "shoutboxmailer")
}

func SendAutoReplyShoutboxMailer(c *fiber.Ctx) error {
	collection := ShoutboxMailer()

	var req models.RequestShoutbox
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).SendString("Invalid request body")
	}

	// Sender credentials
	from := "magic899shoutbox@gmail.com"
	fromName := "Shoutbox Inquiry"
	password := "qbyq rtay vqml tzkn"

	// SMTP Config
	smtpHost := "smtp.gmail.com"
	smtpPort := "587"

	// Authenticate SMTP
	auth := smtp.PlainAuth("", from, password, smtpHost)

	// Email Content for the requester
	subject := "Shoutbox Inquiry - " + req.Title
	bodyRequester := fmt.Sprintf(`
		<html>
		<body>
			<h3>Hello %s,</h3>
			<p>Thank you for your shoutbox request regarding "<b>%s</b>". We have received your details and will get back to you soon.</p>
			<p><b>Event Date:</b> %s</p>
			<p><b>Radio Spiel:</b> %s</p>
			<p>Best regards,<br>Magic 899 Team</p>
		</body>
		</html>
	`, req.Name, req.Title, req.Event_date, req.Radio_spiel)

	// Email Content for Waren Gador
	subjectAdmin := "New Shoutbox Inquiry Received"
	bodyAdmin := fmt.Sprintf(`
		<html>
		<body>
			<h3>Hello Magic Shoutbox,</h3>
			<p>A new shoutbox inquiry has been received.</p>
			<p><b>Name:</b> %s</p>
			<p><b>Email:</b> %s</p>
			<p><b>School Name:</b> %s</p>
			<p><b>Phone number:</b> %s</p>
			<p><b>School Phone number:</b> %s</p>
			<p><b>Title:</b> %s</p>
			<p><b>Event Date:</b> %s</p>
			<p><b>Radio Spiel:</b> %s</p>
			<p>Best regards,<br>Magic 899 System</p>
		</body>
		</html>
	`,
		req.Name,
		req.Email,
		req.School_name,
		req.Contact,
		req.School_contact,
		req.Title,
		req.Event_date,
		req.Radio_spiel)

	// Function to send email
	sendEmail := func(to []string, subject, body string) error {
		message := []byte(
			"MIME-version: 1.0;\n" +
				"Content-Type: text/html; charset=\"UTF-8\";\n" +
				"From: \"" + fromName + "\" <" + from + ">\n" +
				"To: " + to[0] + "\n" +
				"Subject: " + subject + "\n\n" + body)
		return smtp.SendMail(smtpHost+":"+smtpPort, auth, from, to, message)
	}

	// Send email to requester
	err := sendEmail([]string{req.Email}, subject, bodyRequester)
	if err != nil {
		fmt.Println("Error sending email to requester:", err)
		return c.Status(500).SendString("Failed to send confirmation email to requester")
	}

	// Send email to Waren Gador
	err = sendEmail([]string{"magic899shoutbox@gmail.com"}, subjectAdmin, bodyAdmin)
	if err != nil {
		fmt.Println("Error sending email to admin:", err)
		return c.Status(500).SendString("Failed to send inquiry email to admin")
	}

	// Save email request to MongoDB
	now := primitive.NewDateTimeFromTime(time.Now())
	mailer := models.RequestShoutbox{
		ID:             primitive.NewObjectID(),
		Name:           req.Name,
		School_name:    req.School_name,
		Email:          req.Email,
		Position:       req.Position,
		Contact:        req.Contact,
		School_contact: req.School_contact,
		Organization:   req.Organization,
		Title:          req.Title,
		Event_date:     req.Event_date,
		Radio_spiel:    req.Radio_spiel,
		Created_at:     now,
		Updated_at:     now,
	}

	_, err = collection.InsertOne(c.Context(), mailer)
	if err != nil {
		fmt.Println("Error saving to MongoDB:", err)
		return c.Status(500).SendString("Failed to save email request")
	}

	// Return a success response
	return c.SendString("Auto-reply email sent to requester and admin successfully!")
}
