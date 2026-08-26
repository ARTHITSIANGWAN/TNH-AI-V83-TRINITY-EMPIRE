package main

import (
	"fmt"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
)

// Structural Scaffolding: โครงสร้าง Payload รับข้อมูล
type CommandRequest struct {
	CommandID string                 `json:"command_id"`
	Sender    string                 `json:"sender"`
	Action    string                 `json:"action"`
	Payload   map[string]interface{} `json:"payload"`
}

func main() {
	// สร้าง Fiber App แบบ Zero-Garbage / Multi-Core Optimization
	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
		ServerHeader:          "TNH-AI Engine",
	})

	// Endpoint: POST /process ( Port 8080 )
	app.Post("/process", func(c *fiber.Ctx) error {
		var req CommandRequest

		// Parse JSON Payload
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status":  "error",
				"message": "No data received or invalid JSON format",
			})
		}

		// Logging การรับคำสั่งแบบ Kaewta Supervisor
		log.Printf("📩 [Kaewta Go Agent] Received Command ID: %s from %s", req.CommandID, req.Sender)
		log.Printf("🎬 Action: %s | Payload: %v", req.Action, req.Payload)

		// ดึงค่า Project Name จาก Payload Map
		projectName := "Unknown"
		if val, exists := req.Payload["project"]; exists {
			projectName = fmt.Sprintf("%v", val)
		}

		analysisResult := fmt.Sprintf("Analysis for %s completed successfully.", projectName)

		// คืนค่า JSON Response ทันที
		return c.JSON(fiber.Map{
			"status":       "completed",
			"command_id":   req.CommandID,
			"processed_by": "Kaewta-Supervisor-GoCore",
			"result":       analysisResult,
			"timestamp":    time.Now().Format(time.RFC3339),
		})
	})

	// เปิดฟังพอร์ต 8080 (Multi-Core Execution)
	port := ":8080"
	fmt.Printf("✨ Kaewta Go Agent active on http://127.0.0.1%s (Multi-Core Ready)\n", port)
	log.Fatal(app.Listen(port))
}
