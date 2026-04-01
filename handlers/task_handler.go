package handlers

import (
	"strconv"
	"strings"

	"stability-test-task-api/models"
	"stability-test-task-api/store"

	"github.com/gofiber/fiber/v2"
)

func GetTasks(c *fiber.Ctx) error {
	tasks := store.GetAllTasks()
	return c.JSON(tasks)
}

func GetTask(c *fiber.Ctx) error {
	idParam := c.Params("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid task ID",
		})
	}

	task := store.GetTaskByID(id)

	if task == nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "Task not found",
		})
	}

	return c.JSON(task)
}

func CreateTask(c *fiber.Ctx) error {
	var task models.Task

	if err := c.BodyParser(&task); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if strings.TrimSpace(task.Title) == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Title is required",
		})
	}

	newTask := store.AddTask(task)
	return c.Status(201).JSON(newTask)
}

func DeleteTask(c *fiber.Ctx) error {
	idParam := c.Params("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid task ID",
		})
	}

	deleted := store.DeleteTask(id)

	if !deleted {
		return c.Status(404).JSON(fiber.Map{
			"error": "Task not found",
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"message": "Task deleted successfully",
	})
}
