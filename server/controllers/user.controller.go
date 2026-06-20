package controllers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"magic899-server/server/db"
	"magic899-server/server/middleware"
	"magic899-server/server/models"
	"net/http"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

func UserCollectionInit() *mongo.Collection {
	return db.GetCollection("magic899_db", "users")
}

func LoginUser(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	sampleCollection := UserCollectionInit()

	var loginData struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	// Parse the request body into the loginData struct
	if err := c.BodyParser(&loginData); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Find the sample user by email
	var sampleUser models.Users
	err := sampleCollection.FindOne(ctx, bson.M{"email": loginData.Email}).Decode(&sampleUser)
	if err != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid email or password"})
	}

	// Verify the password
	if err := bcrypt.CompareHashAndPassword([]byte(sampleUser.Password), []byte(loginData.Password)); err != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid email or password"})
	}

	// Generate JWT token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"email": sampleUser.Email,
		"exp":   time.Now().Add(time.Hour * 24).Unix(),
	})

	// Retrieve the secret key from environment variables
	secret, exists := os.LookupEnv("SECRET")
	if !exists {
		log.Println("SECRET environment variable is not set")
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Internal server error"})
	}

	// Sign and get the complete encoded token as a string using the secret
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to generate token"})
	}

	// Set HttpOnly cookie
	c.Cookie(&fiber.Cookie{
		Name:     "token",
		Value:    tokenString,
		Expires:  time.Now().Add(24 * time.Hour),
		Secure:   os.Getenv("ENV") == "production", // Use true in production
		HTTPOnly: true,
		SameSite: "Lax",
	})

	// Return success message without exposing the token
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Login successful",
		"token":   tokenString,
	})
}
func LoginUserAdminPanel(c *fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	sampleCollection := UserCollectionInit()

	var loginData struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	// Parse the request body into the loginData struct
	if err := c.BodyParser(&loginData); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	// Find the sample user by email
	var sampleUser models.Users
	err := sampleCollection.FindOne(ctx, bson.M{"email": loginData.Email}).Decode(&sampleUser)
	if err != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid email or password"})
	}

	// Verify the password
	if err := bcrypt.CompareHashAndPassword([]byte(sampleUser.Password), []byte(loginData.Password)); err != nil {
		return c.Status(http.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid email or password"})
	}

	// Generate JWT token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"email": sampleUser.Email,
		"exp":   time.Now().Add(time.Hour * 24).Unix(),
	})

	// Retrieve the secret key from environment variables
	secret, exists := os.LookupEnv("SECRET")
	if !exists {
		log.Println("SECRET environment variable is not set")
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Internal server error"})
	}

	// Sign and get the complete encoded token as a string using the secret
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to generate token"})
	}

	// Set HttpOnly cookie
	c.Cookie(&fiber.Cookie{
		Name:     "token",
		Value:    tokenString,
		Expires:  time.Now().Add(1 * time.Minute),
		Secure:   true,
		SameSite: "Lax",
	})

	c.Cookie(&fiber.Cookie{
		Name: "authUser",
		Value: func() string {
			userJSON, err := json.Marshal(sampleUser)
			if err != nil {
				log.Println("Error marshaling user:", err)
				return ""
			}
			return string(userJSON)
		}(),
		Secure:   true,
		SameSite: "Lax",
	})

	user := models.UserNoPass{
		First_name:   sampleUser.First_name,
		Last_name:    sampleUser.Last_name,
		Email:        sampleUser.Email,
		User_profile: sampleUser.User_profile,
		Cover_photo:  sampleUser.Cover_photo,
		Bio:          sampleUser.Bio,
		Role:         sampleUser.Role,
	}

	// Return success message without exposing the token
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"message": "Login successful",
		"token":   tokenString,
		"user":    user,
	})
}

// Get all users (Admin-only)
func GetUsers(c *fiber.Ctx) error {

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	userCollection := UserCollectionInit()
	var users []models.UserNoPass

	cursor, err := userCollection.Find(ctx, bson.M{})
	if err != nil {
		log.Println("Error fetching users:", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to fetch users",
		})
	}
	if err = cursor.All(ctx, &users); err != nil {
		log.Println("Error decoding users:", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to decode users",
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"users": users})
}

// Get a single user
func GetUser(c *fiber.Ctx) error {
	userID := c.Params("id")
	// No role validation required, so proceed to fetch the user based on user ID
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	userCollection := UserCollectionInit()
	var user models.Users
	err := userCollection.FindOne(ctx, bson.M{"_id": userID}).Decode(&user)
	if err != nil {
		log.Println("Error fetching user:", err)
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"message": "User not found",
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"user": user})
}

// Create a new user (requires valid access code)
func CreateUser(c *fiber.Ctx) error {
	var request struct {
		AccessCode string       `json:"access_code" validate:"required"`
		User       models.Users `json:"user" validate:"required"`
	}

	// Parse the request body
	if err := c.BodyParser(&request); err != nil {
		log.Println("Error parsing request body:", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request body",
		})
	}

	// Validate access code for creating a user and fetch its associated role
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	accessCodeCollection := db.GetCollection("magic899_db", "access_codes")
	var accessCode models.AccessCode
	err := accessCodeCollection.FindOne(ctx, bson.M{"code": request.AccessCode}).Decode(&accessCode)
	if err != nil {
		log.Println("Access code not found:", err)
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"message": "Invalid access code",
		})
	}

	// Check if the access code has expired
	if time.Now().After(accessCode.ExpiresAt.Time()) {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"message": "Access code has expired",
		})
	}

	// Validate the role associated with the access code
	if accessCode.Role != request.User.Role {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"message": fmt.Sprintf("Access code is not suitable for the role '%s'", request.User.Role),
		})
	}

	// Check if the user email already exists
	userCollection := UserCollectionInit()
	var existingUser models.Users
	err = userCollection.FindOne(context.Background(), bson.M{"email": request.User.Email}).Decode(&existingUser)
	if err == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Email already exists",
		})
	}

	// Generate the unique_id
	if request.User.First_name == nil || request.User.Last_name == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "First and last name are required to generate unique_id",
		})
	}

	firstName := *request.User.First_name
	lastName := *request.User.Last_name
	birthYear := time.Now().Year() // Replace this with the actual birth year if available in user data

	// Ensure at least 3 letters from first and last name
	firstNamePart := firstName[:min(len(firstName), 3)]
	lastNamePart := lastName[:min(len(lastName), 3)]

	// Format the unique_id
	request.User.Unique_id = fmt.Sprintf("%03d%s%s", birthYear%1000, firstNamePart, lastNamePart)

	// Generate the username if not provided
	if request.User.Username == "" {
		request.User.Username = fmt.Sprintf("%s%s", firstName, lastName)
	}

	// Set timestamps
	currentTime := time.Now()
	request.User.Created_at = primitive.NewDateTimeFromTime(currentTime)
	request.User.Updated_at = primitive.NewDateTimeFromTime(currentTime)

	// Hash the password
	if request.User.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.User.Password), bcrypt.DefaultCost)
		if err != nil {
			log.Println("Error hashing password:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to hash password",
			})
		}
		request.User.Password = string(hashedPassword)
	}

	// Insert the user into the database
	insertResult, err := userCollection.InsertOne(context.Background(), request.User)
	if err != nil {
		log.Println("Error inserting user:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create user",
		})
	}

	// Fetch the created user with its ID from the database
	var createdUser models.Users
	err = userCollection.FindOne(context.Background(), bson.M{"_id": insertResult.InsertedID}).Decode(&createdUser)
	if err != nil {
		log.Println("Error fetching the created user:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to retrieve created user",
		})
	}

	// Return success response with the created user data
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "User created successfully",
		"user":    createdUser,
	})
}

// Update user details
func UpdateUser(c *fiber.Ctx) error {
	userID := c.Params("id")

	// Authorization: Allow only Admin or the user themselves
	if c.Locals("role") != "Admin" && c.Locals("userID") != userID {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"message": "Access denied",
		})
	}

	// Parse the request body for updates
	var updates bson.M
	if err := c.BodyParser(&updates); err != nil {
		log.Println("Error parsing request body:", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid request body",
		})
	}

	// Fetch the existing user details to update dependent fields
	userCollection := UserCollectionInit()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var existingUser models.Users
	err := userCollection.FindOne(ctx, bson.M{"_id": userID}).Decode(&existingUser)
	if err != nil {
		log.Println("Error fetching user:", err)
		return c.Status(http.StatusNotFound).JSON(fiber.Map{
			"message": "User not found",
		})
	}

	// Update the `unique_id` if `First_name` or `Last_name` is being updated
	var firstName, lastName string
	if updates["first_name"] != nil {
		firstName = updates["first_name"].(string)
	} else if existingUser.First_name != nil {
		firstName = *existingUser.First_name
	}

	if updates["last_name"] != nil {
		lastName = updates["last_name"].(string)
	} else if existingUser.Last_name != nil {
		lastName = *existingUser.Last_name
	}

	if firstName != "" && lastName != "" {
		// Generate the new unique_id
		birthYear := time.Now().Year() // Replace with actual birth year if available
		firstNamePart := firstName[:min(len(firstName), 3)]
		lastNamePart := lastName[:min(len(lastName), 3)]
		updates["unique_id"] = fmt.Sprintf("%03d%s%s", birthYear%1000, firstNamePart, lastNamePart)
	}

	// Update the `updated_at` timestamp
	updates["updated_at"] = primitive.Timestamp{T: uint32(time.Now().Unix())}

	// Update the user in the database
	_, err = userCollection.UpdateOne(ctx, bson.M{"_id": userID}, bson.M{"$set": updates})
	if err != nil {
		log.Println("Error updating user:", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to update user",
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "User updated successfully"})
}

func DeleteUser(c *fiber.Ctx) error {
	var request struct {
		AccessCode string `json:"access_code" validate:"required"`
	}

	// Parse the request body
	if err := c.BodyParser(&request); err != nil {
		log.Println("Error parsing request body:", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"message": "Invalid request body"})
	}

	// Validate access code for deleting a user
	valid, err := middleware.ValidateAccessCode(request.AccessCode)
	if err != nil || !valid {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"message": "Invalid or expired access code",
		})
	}

	// Get the user ID from the request parameters
	userID := c.Params("id")

	// Delete the user from the database
	userCollection := UserCollectionInit()
	_, err = userCollection.DeleteOne(context.Background(), bson.M{"_id": userID})
	if err != nil {
		log.Println("Error deleting user:", err)
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete user",
		})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "User deleted successfully"})
}
