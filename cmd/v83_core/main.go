// Project : TNH-AI-V83-TRINITY-EMPIRE
// Folder  : cmd/v83_core/
// File    : main.go
// Purpose : Core Engine V83 พร้อม Health Check, Graceful Shutdown และ Middleware มาตรฐาน
package main

import (
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

// SystemManifest โครงสร้างข้อมูลสถานะระบบ (System Status Schema)
type SystemManifest struct {
	ProjectName string    `json:"project_name"`
	Version     string    `json:"version"`
	Layer       int       `json:"layer"`
	Status      string    `json:"status"`
	Timestamp   time.Time `json:"timestamp"`
}

// getPort ดึงค่าพอร์ตจาก Environment Variable หรือใช้ค่ามาตรฐาน 8080
func getPort() string {
	if p := os.Getenv("PORT"); p != "" {
		return p
	}
	return "8080"
}

func main() {
	// 1. ตั้งค่า Structured Logger (JSON Handler) ตามมาตรฐาน V83
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	// 2. กำหนดค่าเริ่มต้นให้กับ Fiber App พร้อมระบุ AppName
	app := fiber.New(fiber.Config{
		AppName:               "TNH-AI-V83-TRINITY-EMPIRE",
		DisableStartupMessage: false,
	})

	// 3. ติดตั้ง Middleware พื้นฐาน (Recover ป้องกัน Service ล่มจาก Panic)
	app.Use(recover.New())

	// 4. กำหนด Endpoint: Health Check สำหรับตรวจสอบสถานะระบบจริง
	app.Get("/health", func(c *fiber.Ctx) error {
		status := "operational"

		manifest := SystemManifest{
			ProjectName: "TNH-AI-V83-TRINITY-EMPIRE",
			Version:     "v83.0.0",
			Layer       : 83,
			Status:      status,
			Timestamp:   time.Now(),
		}

		logger.Info("health check executed successfully", slog.String("status", status))
		return c.Status(fiber.StatusOK).JSON(manifest)
	})

	// 5. ระบบจัดการ Graceful Shutdown (ปิดระบบอย่างปลอดภัยเมื่อได้รับ Signal จากระบบ)
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		<-sigChan

		logger.Info("shutting down TNH V83 core engine gracefully...")
		_ = app.Shutdown()
	}()

	// 6. เริ่มต้นรันเซิร์ฟเวอร์
	port := getPort()
	logger.Info("starting TNH V83 core engine", slog.String("port", port))

	if err := app.Listen(":" + port); err != nil {
		logger.Error("server startup failed", slog.String("error", err.Error()))
		os.Exit(1) // ป้องกัน Process ค้างเมื่อเกิดข้อผิดพลาดขณะเริ่มระบบ
	}
}

