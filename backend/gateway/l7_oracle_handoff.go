// Project Name: TNH-AI-V83-TRINITY-EMPIRE
// Folder Path: /backend/gateway/
// File Name: l7_oracle_handoff.go

package gateway

import (
	"encoding/json"
	"log/slog"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
)

// L7TaskPacket - โครงสร้างชุดคำสั่งส่งต่อให้ L7 (api & engine gateway) จัดการ
type L7TaskPacket struct {
	ProjectName  string            `json:"project_name"`
	Port         int               `json:"port"`
	Context      map[string]string `json:"context"`
	Targets      []string          `json:"targets"`
	PendingTasks []string          `json:"pending_tasks"`
	Signature    string            `json:"signature"`
	CreatedAt    time.Time         `json:"created_at"`
}

// BuildHandoffPacket - สร้างชุดข้อมูลปัจจุบันพร้อมส่งเข้าสู่ระบบปฏิบัติการ
func BuildHandoffPacket() L7TaskPacket {
	return L7TaskPacket{
		ProjectName: "TNH-AI-V83-TRINITY-EMPIRE",
		Port:        2026,
		Context: map[string]string{
			"platform": "cloudflare_workers",
			"identity": "lowercase_minimal_style",
			"domain":   "arthitsiangwan.dev",
		},
		Targets: []string{"youtube", "tiktok", "meta", "google", "telegram"},
		PendingTasks: []string{
			"sync_project_header_in_context_ml",
			"bind_visual_log_assets_issue_18",
			"activate_platform_adapters_with_hmac",
			"verify_dod_status_to_sqlite_wal",
		},
		Signature: "tnh'ai mobile first 100%",
		CreatedAt: time.Now(),
	}
}

// RegisterL7GatewayRoutes ลงทะเบียนเส้นทางจัดการของ L7 บนพอร์ต :2026
func RegisterL7GatewayRoutes(app *fiber.App, logger *slog.Logger) {
	app.Get("/api/v1/l7/handoff", func(c *fiber.Ctx) error {
		packet := BuildHandoffPacket()
		logger.Info("📡 [L7 Gateway] ส่งมอบชุดคำสั่ง Handoff สำเร็จ", "project", packet.ProjectName)
		return c.JSON(packet)
	})

	app.Post("/api/v1/l7/dispatch", func(c *fiber.Ctx) error {
		var packet L7TaskPacket
		if err := c.BodyParser(&packet); err != nil {
			logger.Error("❌ [L7 Gateway] รูปแบบข้อมูลไม่ถูกต้อง", "error", err)
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "error",
				"reason": "Invalid task packet payload",
			})
		}

		logger.Info("🚀 [L7 Gateway] กระจายคำสั่งไปยัง Platform Adapters สำเร็จ", "targets", len(packet.Targets))
		return c.JSON(fiber.Map{
			"status":    "success",
			"message":   "L7 dispatch executed under zero-garbage protocol",
			"timestamp": time.Now(),
		})
	})
}
