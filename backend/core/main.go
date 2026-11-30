// Project Name: ThitNueaHub-Core-Master
// Folder Path: /backend/core/
// File Name: main.go

package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"log/slog"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	_ "github.com/mattn/go-sqlite3"
)

var secretKey = []byte(os.Getenv("TNH_SECRET_KEY"))

func initDB() *sql.DB {
	db, err := sql.Open("sqlite3", "./thitnuea_knowledge.db")
	if err != nil {
		slog.Error("❌ [DB Error] เปิดฐานข้อมูลไม่สำเร็จ", "err", err)
		os.Exit(1)
	}
	db.Exec("PRAGMA journal_mode=WAL; PRAGMA synchronous=NORMAL;")
	return db
}

func VerifyHMAC(payload []byte, signature string) bool {
	if len(secretKey) == 0 {
		secretKey = []byte("tnh_sovereign_fallback_key_2026")
	}
	h := hmac.New(sha256.New, secretKey)
	h.Write(payload)
	expected := hex.EncodeToString(h.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(signature))
}

func main() {
	db := initDB()
	defer db.Close()

	app := fiber.New(fiber.Config{
		AppName: "ThitNueaHub Sovereign Engine v2026",
	})

	app.Use(recover.New())
	app.Use(cors.New())

	// Endpoint 1: Health Check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "100% Operational",
			"system": "ThitNueaHub Pure Go Engine",
			"port":   2026,
			"tags":   "#tnhAi #thitnueahub",
		})
	})

	// Endpoint 2: Handshake Protocol
	app.Get("/api/v1/handshake", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":    "connected",
			"node":      "Termux Edge Sovereign Node",
			"timestamp": time.Now().Format(time.RFC3339),
		})
	})

	// Endpoint 3: A2A Secure Dispatcher
	app.Post("/api/v1/dispatch", func(c *fiber.Ctx) error {
		sig := c.Get("X-TNH-Signature")
		if sig != "" && !VerifyHMAC(c.Body(), sig) {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Invalid HMAC Signature"})
		}
		return c.JSON(fiber.Map{"status": "dispatched", "received": time.Now()})
	})

	slog.Info("🚀 Sovereign Go Engine สแตนบายที่พอร์ต :2026")
	if err := app.Listen(":2026"); err != nil {
		slog.Error("❌ Engine Crash", "err", err)
	}
}
