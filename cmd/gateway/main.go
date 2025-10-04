package main

import (
	"log"

	"jobhive-api-gateway/pkg/config"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	cfg := config.LoadConfig()

	app := fiber.New()

	app.Use(logger.New())

	// Health check endpoint
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "API Gateway is running"})
	})

	// put restriction to allow only from certain origins
	// app.Use(cors.New(cors.Config{
	// 	AllowOrigins: "http://example.com, http://anotherdomain.com",
	// }))

	// Dynamically create routes from the configuration file
	// for _, service := range cfg.Services {
	// 	log.Printf("Registering placeholder route for service: %s", service.Name)

	// 	placeholderHandler := func(c *fiber.Ctx) error {
	// 		msg := fmt.Sprintf("Placeholder for %s. Path: %s", service.Name, c.Path())
	// 		return c.JSON(fiber.Map{"message": msg})
	// 	}

	// 	// The "/*" allows this to catch all sub-paths
	// 	app.All(service.RoutePrefix+"/*", placeholderHandler)
	// }

	// Start the server
	addr := cfg.Server.Port
	log.Printf("API Gateway is listening on %s", addr)
	log.Fatal(app.Listen(addr))
}
