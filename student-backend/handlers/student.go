package handlers

import (
	"log"
	"strconv"
	"time"

	"student-backend/config"
	"student-backend/repository"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

// GetStudentMarks
// Flow:
// JWT → Redis → DB Function → Redis → Response
func GetStudentMarks(c *fiber.Ctx) error {

	studentID := c.Params("id")
	cacheKey := "student:marks:" + studentID

	// 1. Try Redis cache
	val, err := config.Redis.Get(config.Ctx, cacheKey).Result()
	if err == nil {
		log.Println("Cache HIT for student:", studentID)
		return c.JSON(fiber.Map{
			"student_id": studentID,
			"marks":      val,
			"source":     "cache",
		})
	}

	if err != redis.Nil {
		log.Println("Redis error:", err)
	}

	log.Println("Cache MISS for student:", studentID)

	// 2. Cache miss → call DB function
	marks, err := repository.GetStudentMarks(studentID)
	if err != nil {
		return c.Status(500).SendString("Failed to fetch student marks")
	}

	// 3. Save to Redis (TTL 30s)
	config.Redis.Set(
		config.Ctx,
		cacheKey,
		strconv.Itoa(marks),
		30*time.Second,
	)

	return c.JSON(fiber.Map{
		"student_id": studentID,
		"marks":      marks,
		"source":     "database",
	})
}

// UpdateStudentMarks
// Flow:
// JWT → DB Procedure → Trigger → Cache Invalidation
func UpdateStudentMarks(c *fiber.Ctx) error {

	studentID := c.Params("id")

	type Request struct {
		Marks int `json:"marks"`
	}

	var req Request
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).SendString("Invalid request body")
	}

	// Call DB procedure
	err := repository.UpdateStudentMarks(studentID, req.Marks)
	if err != nil {
		return c.Status(500).SendString("Failed to update marks")
	}

	// Invalidate cache
	cacheKey := "student:marks:" + studentID
	config.Redis.Del(config.Ctx, cacheKey)

	log.Println("Marks updated & cache cleared for student:", studentID)

	return c.SendString("Marks updated successfully")
}
