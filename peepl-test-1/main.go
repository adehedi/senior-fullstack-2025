package main

import (
	"log"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/gofiber/fiber/v2"
)

type User struct {
	Realname  string `json:"realname"`
	Email     string `json:"email"`
	Password  string `json:"password"`
	CreatedAt time.Time
}

func main() {
	app := fiber.New()

	// Connect to Redis
	redisClient := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})

	// Create a new user
	app.Post("/users", func(c *fiber.Ctx) error {
		var user User

		if err := c.BodyParser(&user); err != nil {
			return c.Status(400).JSON(&fiber.Map{
				"status":  "error",
				"message": err.Error(),
			})
		}

		// Save user to Redis
		userKey := user.Email
		redisResult := redisClient.HMSet(c.Context(), userKey, "realname", user.Realname, "email", user.Email, "password", user.Password, "created_at", user.CreatedAt)
		if err := redisResult.Err(); err != nil {
			return c.Status(500).JSON(&fiber.Map{
				"status":  "error",
				"message": err.Error(),
			})
		}

		return c.Status(201).JSON(&fiber.Map{
			"status":  "success",
			"message": "User created successfully",
		})
	})

	// Login user
	app.Post("/login", func(c *fiber.Ctx) error {
		var user User

		if err := c.BodyParser(&user); err != nil {
			return c.Status(400).JSON(&fiber.Map{
				"status":  "error",
				"message": err.Error(),
			})
		}

		// Retrieve user from Redis
		redisUser, err := redisClient.Get(c.Context(), user.Email).Result()
		if err != nil {
			return c.Status(500).JSON(&fiber.Map{
				"status":  "error",
				"message": err.Error(),
			})
		}

		// Check password
		if redisUser == user.Password {
			return c.Status(200).JSON(&fiber.Map{
				"status":  "success",
				"message": "Login successful",
			})
		}

		return c.Status(401).JSON(&fiber.Map{
			"status":  "error",
			"message": "Invalid password",
		})
	})

	log.Fatal(app.Listen(":3000"))
}
