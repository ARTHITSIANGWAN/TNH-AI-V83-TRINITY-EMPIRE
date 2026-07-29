package main

import (
	"log/slog"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
)

type SystemManifest struct {
	ProjectName string    `json:"project_name"`
	FolderPath  string    `json:"folder_path"`
	Layer       int       `json:"layer"`
	Status      string    `json:"status"`
	Timestamp   time.Time `json:"timestamp"`
}

func main() {
	// สร้าง logger มาตรฐานแบบ Zero-Garbage (slog)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// เปิดใช้งาน Fiber Engine ความเร็วสูง
	app := fiber.New(fiber.Config{
		AppName: "thitnueahub-admin",
	})

	// Endpoint ตรวจสอบสถานะสุขภาพของระบบเลเยอร์ 11
	app.Get("/health", func(c *fiber.Ctx) error {
		manifest := SystemManifest{
			ProjectName: "thitnueahub-admin",
			FolderPath:  "/workspaces/thitnueahub-admin",
			Layer:       11,
			Status:      "operational_zero_garbage_100_percent",
			Timestamp:   time.Now(),
		}
		logger.Info("thitnueahub-admin health check passed", slog.String("project", manifest.ProjectName))
		return c.JSON(manifest)
	})

	// สั่งรันเซิร์ฟเวอร์ที่พอร์ต 8080
	logger.Info("starting thitnueahub-admin core engine on port 8080...")
	if err := app.Listen(":8080"); err != nil {
		logger.Error("server startup failed", slog.String("error", err.Error()))
	}
}

