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
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	app := fiber.New(fiber.Config{
		AppName: "thitnueahub-admin",
	})

	app.Get("/fix", func(c *fiber.Ctx) error {
		logger.Error("syntax error detected in bash terminal due to direct go code pasting", slog.String("fix", "use go run or build instead of pasting into bash"))
		return c.JSON(terminalErrorFix{
			Project: "thitnueahub-admin",
			Action:  "prevent_bash_syntax_error",
			Status:  "resolved",
		})
	})

	logger.Info("thitnueahub-admin error recovery engine running on port 8080...")
	if err := app.Listen(":8080"); err != nil {
		logger.Error("server failed", slog.String("error", err.Error()))
	}
}

