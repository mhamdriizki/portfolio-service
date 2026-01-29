package handlers

import (
	"github.com/gofiber/fiber/v2"
	"github.com/mhamdriizki/portfolio-service/internal/database"
	"github.com/mhamdriizki/portfolio-service/internal/models"
	"github.com/mhamdriizki/portfolio-service/internal/utils"
)

func GetProjects(c *fiber.Ctx) error {
	var projects []models.Project
	database.DB.Find(&projects)
	return c.JSON(projects)
}

func CreateProject(c *fiber.Ctx) error {
	type CreateProjectRequest struct {
		Title       string   `json:"title"`
		Description string   `json:"description"`
		TechStack   []string `json:"tech_stack"`
		DemoURL     string   `json:"demo_url"`
		RepoURL     string   `json:"repo_url"`
		IsFeatured  bool     `json:"is_featured"`
		ImageBase64 string   `json:"image_base64"`
	}

	var req CreateProjectRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input"})
	}

	project := models.Project{
		Title:       req.Title,
		Description: req.Description,
		TechStack:   req.TechStack,
		DemoURL:     req.DemoURL,
		RepoURL:     req.RepoURL,
		IsFeatured:  req.IsFeatured,
	}

	if req.ImageBase64 != "" {
		filename, err := utils.SaveBase64Image(req.ImageBase64)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid image data"})
		}
		project.ImageURL = filename
	}

	if err := database.DB.Create(&project).Error; err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Could not create project"})
	}

	return c.JSON(project)
}

func UpdateProject(c *fiber.Ctx) error {
	id := c.Params("id")
	var project models.Project

	if err := database.DB.First(&project, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Project not found"})
	}

	type UpdateProjectRequest struct {
		Title       string   `json:"title"`
		Description string   `json:"description"`
		TechStack   []string `json:"tech_stack"`
		DemoURL     string   `json:"demo_url"`
		RepoURL     string   `json:"repo_url"`
		IsFeatured  bool     `json:"is_featured"`
		ImageBase64 string   `json:"image_base64"`
	}

	var req UpdateProjectRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid input"})
	}

	project.Title = req.Title
	project.Description = req.Description
	project.TechStack = req.TechStack
	project.DemoURL = req.DemoURL
	project.RepoURL = req.RepoURL
	project.IsFeatured = req.IsFeatured

	if req.ImageBase64 != "" {
		filename, err := utils.SaveBase64Image(req.ImageBase64)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid image data"})
		}
		project.ImageURL = filename
	}

	database.DB.Save(&project)
	return c.JSON(project)
}

func DeleteProject(c *fiber.Ctx) error {
	id := c.Params("id")
	var project models.Project

	if err := database.DB.First(&project, id).Error; err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Project not found"})
	}

	database.DB.Delete(&project)
	return c.JSON(fiber.Map{"message": "Project deleted"})
}
