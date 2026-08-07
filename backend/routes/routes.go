package routes

import (
	"backend/database"
	"backend/models"
	"context"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v3"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func ContactRoutes(app *fiber.App) {
	collection := database.GetCollection("contacts")

	// 1. Signature uses fiber.Ctx interface (no pointer '*')
	app.Post("/contacts", func(c fiber.Ctx) error {
		var contact models.Contact

		// 2. Fiber v3 replaces c.BodyParser with c.Bind().JSON()
		if err := c.Bind().JSON(&contact); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "cannot parse JSON",
			})
		}

		contact.ID = primitive.NewObjectID()

		if err := contact.Encrypt(); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
		defer cancel()

		_, err := collection.InsertOne(ctx, contact)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "failed to insert contact",
			})
		}

		// Return plaintext to the client
		_ = contact.Decrypt()

		return c.Status(fiber.StatusCreated).JSON(contact)
	})

	app.Get("/contacts", func(c fiber.Ctx) error {
		// 1. Use c.Context() instead of context.Background() so request cancellations propagate
		ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
		defer cancel()

		cursor, err := collection.Find(ctx, bson.M{})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "failed to fetch contacts",
			})
		}
		defer cursor.Close(ctx) // Best practice: ensure the cursor is closed when done

		var contacts []models.Contact
		if err = cursor.All(ctx, &contacts); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "cursor error",
			})
		}

		for i := range contacts {
			if err := contacts[i].Decrypt(); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": err.Error(),
				})
			}
		}

		return c.JSON(contacts)
	})

	// GET /contacts/:id
	app.Get("/contacts/:id", func(c fiber.Ctx) error {
		idParam := c.Params("id")
		objID, err := primitive.ObjectIDFromHex(idParam)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
		}

		ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
		defer cancel()

		var contact models.Contact
		err = collection.FindOne(ctx, bson.M{"_id": objID}).Decode(&contact)
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "contact not found"})
		} else if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch contact"})
		}

		// contacts decryption
		if err := contact.Decrypt(); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		return c.JSON(contact)

	})

	// PUT /contacts/:id
	app.Put("/contacts/:id", func(c fiber.Ctx) error {
		idParam := c.Params("id")
		objID, err := primitive.ObjectIDFromHex(idParam)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
		}

		var contact models.Contact
		// Fiber v3 binding API: c.Bind().JSON() instead of c.BodyParser()
		if err := c.Bind().JSON(&contact); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "cannot parse JSON"})
		}

		if err := contact.Encrypt(); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		update := bson.M{"$set": contact}
		ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
		defer cancel()

		result, err := collection.UpdateOne(ctx, bson.M{"_id": objID}, update)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to update"})
		}

		// Check if any document actually matched the ID
		if result.MatchedCount == 0 {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "contact not found"})
		}

		return c.JSON(fiber.Map{"message": "contact updated"})
	})

	// DELETE /contacts/:id
	app.Delete("/contacts/:id", func(c fiber.Ctx) error {
		idParam := c.Params("id")
		fmt.Println("Deleting contact with ID:", idParam)

		objID, err := primitive.ObjectIDFromHex(idParam)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
		}

		ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
		defer cancel()

		result, err := collection.DeleteOne(ctx, bson.M{"_id": objID})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to delete"})
		}
		if result.DeletedCount == 0 {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "contact not found"})
		}

		return c.JSON(fiber.Map{"message": "contact deleted"})
	})

}
