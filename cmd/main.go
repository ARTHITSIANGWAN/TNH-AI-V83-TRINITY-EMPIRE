package main

import (
	"log/slog"
	"os"

	"github.com/gofiber/fiber/v2"
)

type terminalErrorFix struct {
	Project string `json:"project"`
	Action  string `json:"action"`
	Status  string `json:"status"`
}

func main() {
	// 1. ตั้งค่า Structured Logger (slog) แบบ Zero-Garbage
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// 2. สร้าง Fiber Server
	app := fiber.New(fiber.Config{
		AppName: "thitnueahub-admin",
	})

	// 3. Endpoint สำหรับจัดการปัญหา Syntax Error ใน Terminal
	app.Get("/fix", func(c *fiber.Ctx) error {
		slog.Error("Syntax error detected in terminal due to direct Go code pasting", 
			slog.String("fix", "Use 'go run main.go' or 'go build' instead of pasting directly into bash prompt"),
		)
		
		return c.JSON(terminalErrorFix{
			Project: "thitnueahub-admin",
			Action:  "prevent_bash_syntax_error",
			Status:  "resolved",
		})
	})

	slog.Info("ThitNueaHub Admin Recovery Engine active on port 8080...")
	if err := app.Listen(":8080"); err != nil {
		slog.Error("Server execution failed", slog.String("error", err.Error()))
	}
}
