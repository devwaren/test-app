package controllers

import (
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/tarm/serial" // Package for serial communication
)

func SendSMSWithGSMModem(c *fiber.Ctx) error {
	// Parse the incoming JSON request body into the Request struct
	var request struct {
		Phone   string `json:"phone"`
		Message string `json:"message"`
	}

	// Parse JSON body
	if err := c.BodyParser(&request); err != nil {
		log.Printf("Error parsing request body: %v", err)
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request format"})
	}

	// Ensure phone number is provided
	if request.Phone == "" || request.Message == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Phone number and message are required"})
	}

	// Open serial port for GSM modem
	port, err := serial.OpenPort(&serial.Config{
		Name:     "COM3", // Modify this based on your GSM modem port
		Baud:     9600,   // Modify this if your modem uses a different baud rate
		Size:     8,
		Parity:   serial.ParityNone,
		StopBits: serial.Stop1,
	})
	if err != nil {
		log.Printf("Error opening serial port: %v", err)
		return c.Status(500).JSON(fiber.Map{"error": "Failed to open serial port"})
	}
	defer port.Close()

	// Initialize modem and send SMS using AT commands
	if _, err := port.Write([]byte("AT+CMGF=1\r")); err != nil { // Set SMS format to text
		log.Printf("Error setting text mode: %v", err)
		return c.Status(500).JSON(fiber.Map{"error": "Failed to set modem to text mode"})
	}

	if _, err := port.Write([]byte(fmt.Sprintf("AT+CMGS=\"%s\"\r", request.Phone))); err != nil {
		log.Printf("Error sending phone number: %v", err)
		return c.Status(500).JSON(fiber.Map{"error": "Failed to send phone number"})
	}

	if _, err := port.Write([]byte(request.Message + "\r")); err != nil {
		log.Printf("Error sending message: %v", err)
		return c.Status(500).JSON(fiber.Map{"error": "Failed to send message"})
	}

	if _, err := port.Write([]byte{26}); err != nil { // Send Ctrl+Z to send the message
		log.Printf("Error sending Ctrl+Z to send SMS: %v", err)
		return c.Status(500).JSON(fiber.Map{"error": "Failed to send SMS"})
	}

	return c.Status(200).JSON(fiber.Map{
		"message": "SMS sent successfully",
		"phone":   request.Phone,
	})
}
