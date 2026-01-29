package handlers

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/mhamdriizki/portfolio-service/internal/database"
	"github.com/mhamdriizki/portfolio-service/internal/models"
	"github.com/mhamdriizki/portfolio-service/internal/utils"
)

func GetActivities(c *fiber.Ctx) error {
	var activities []models.Activity
	database.DB.Order("date desc").Find(&activities)
	return c.JSON(activities)
}

func CreateActivity(c *fiber.Ctx) error {
	type CreateActivityRequest struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Type        string `json:"type"`
		Link        string `json:"link"`
		ImageBase64 string `json:"image_base64"` // Expects base64 string
	}

	var req CreateActivityRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input"})
	}

	activity := models.Activity{
		Title:       req.Title,
		Description: req.Description,
		Type:        req.Type,
		Link:        req.Link,
		Date:        time.Now(),
	}

	// Handle Base64 Image Upload
	if req.ImageBase64 != "" {
		filename, err := utils.SaveBase64Image(req.ImageBase64)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid image data"})
		}
		activity.ImageURL = filename
	}

	if err := database.DB.Create(&activity).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Could not create activity"})
	}

	return c.JSON(activity)
}

func DeleteActivity(c *fiber.Ctx) error {
	id := c.Params("id")
	var activity models.Activity

	if err := database.DB.First(&activity, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Activity not found"})
	}

	database.DB.Delete(&activity)
	return c.JSON(fiber.Map{"message": "Activity deleted"})
}
