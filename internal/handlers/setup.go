package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/mhamdriizki/portfolio-service/internal/database"
	"github.com/mhamdriizki/portfolio-service/internal/models"
	"golang.org/x/crypto/bcrypt"
)

func SetupUser(c *fiber.Ctx) error {
	type SetupInput struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	var input SetupInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input"})
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(input.Password), 14)
	user := models.User{
		Username: input.Username,
		Password: string(hash),
	}

	if err := database.DB.Create(&user).Error; err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Could not create user"})
	}

	return c.JSON(user)
}
