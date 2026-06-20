package controllers

import (
	"context"
	"magic899-server/server/db"
	"magic899-server/server/models"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func PollCollectionInit() *mongo.Collection {
	return db.GetCollection("magic899_db", "polls")
}

// GET /api/polls/:id/votes
func GetPollVotes(c *fiber.Ctx) error {
	id := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid poll id",
		})
	}

	var poll models.Poll
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err = PollCollectionInit().FindOne(ctx, bson.M{"_id": objID}).Decode(&poll)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "poll not found",
		})
	}

	return c.JSON(poll)
}

// PATCH /api/polls/:id/vote
func UpdatePollVotes(c *fiber.Ctx) error {
	id := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid poll id",
		})
	}

	var body struct {
		Answer string `json:"answer"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	// find poll
	var poll models.Poll
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err = PollCollectionInit().FindOne(ctx, bson.M{"_id": objID}).Decode(&poll)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "poll not found",
		})
	}

	// update vote count
	updated := false
	for i := range poll.Options {
		if poll.Options[i].Answer == body.Answer {
			poll.Options[i].Votes++
			updated = true
			break
		}
	}
	if !updated {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "answer not found in options",
		})
	}

	// save back to db
	_, err = PollCollectionInit().UpdateOne(
		ctx,
		bson.M{"_id": objID},
		bson.M{
			"$set": bson.M{
				"options":    poll.Options,
				"updated_at": time.Now(),
			},
		},
	)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to update vote",
		})
	}

	return c.JSON(fiber.Map{
		"message": "vote updated successfully",
		"poll":    poll,
	})
}

// Get poll by PollName

func GetPollByName(c *fiber.Ctx) error {
	pollName := c.Params("poll_name")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var poll models.Poll
	err := PollCollectionInit().FindOne(ctx, bson.M{"poll_name": pollName}).Decode(&poll)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "poll not found",
		})
	}
	return c.JSON(poll)
}

// Update poll by PollName
func UpdatePollByName(c *fiber.Ctx) error {
	pollName := c.Params("poll_name")
	var updateData map[string]interface{}
	if err := c.BodyParser(&updateData); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	// Remove fields that should not be updated
	delete(updateData, "created_at")
	// Ensure the `updated_at` field is included and set to the current time
	updateData["updated_at"] = primitive.NewDateTimeFromTime(time.Now())
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	// Update the poll document in the database
	updateResult, err := PollCollectionInit().UpdateOne(ctx, bson.M{"poll_name": pollName}, bson.M{"$set": updateData})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update poll"})
	}
	if updateResult.MatchedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Poll not found"})
	}
	// Retrieve the updated poll document
	var updatedPoll models.Poll
	err = PollCollectionInit().FindOne(ctx, bson.M{"poll_name": pollName}).Decode(&updatedPoll)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch updated poll"})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Poll updated successfully",
	})
}

// Create Poll - for admin use only
func CreatePoll(c *fiber.Ctx) error {
	var poll models.Poll
	if err := c.BodyParser(&poll); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	poll.ID = primitive.NewObjectID()
	poll.Created_At = primitive.NewDateTimeFromTime(time.Now())
	poll.Updated_At = poll.Created_At
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_, err := PollCollectionInit().InsertOne(ctx, poll)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create poll"})
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Poll created successfully",
		"poll":    poll,
	})
}
