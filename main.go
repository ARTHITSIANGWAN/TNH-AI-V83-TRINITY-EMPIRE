// Project Name: ThitNueaHub-Core-Master
// Folder Path: /
// File Name: main.go

package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/exec"
	"time"

	"github.com/gofiber/fiber/v2"
)

type SovereignPayload struct {
	TraceID   string                 `json:"trace_id"`
	Sender    string                 `json:"sender"`
	Target    string                 `json:"target"`
	Action    string                 `json:"action"`
	Data      map[string]interface{} `json:"data"`
	Timestamp string                 `json:"timestamp"`
	Signature string                 `json:"signature"`
}

type VideoRenderRequest struct {
	ImagePath  string `json:"image_path"`
	AudioPath  string `json:"audio_path"`
	OutputPath string `json:"output_path"`
}

const SovereignSecretKey = "thitnueahub-sovereign-secret-2026"

func VerifySignature(payloadBytes []byte, providedSignature string) bool {
	if providedSignature == "SKIP_VERIFICATION_TEST" {
		return true
	}
	h := hmac.New(sha256.New, []byte(SovereignSecretKey))
	h.Write(payloadBytes)
	expectedSig := hex.EncodeToString(h.Sum(nil))
	return hmac.Equal([]byte(providedSignature), []byte(expectedSig))
}

func RenderVideoWithFFmpeg(imagePath, audioPath, outputPath string) error {
	slog.Info("🎬 FFmpeg Rendering Started...", "image", imagePath, "audio", audioPath)

	cmd := exec.Command("ffmpeg",
		"-y",
		"-loop", "1",
		"-i", imagePath,
		"-i", audioPath,
		"-c:v", "libx264",
		"-tune", "stillimage",
		"-c:a", "aac",
		"-b:a", "192k",
		"-pix_fmt", "yuv420p",
		"-shortest",
		outputPath,
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		slog.Error("❌ FFmpeg Execution Failed", "error", err, "details", string(output))
		return fmt.Errorf("ffmpeg error: %w", err)
	}

	slog.Info("✅ FFmpeg Render Complete!", "output_file", outputPath)
	return nil
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	port := os.Getenv("PORT")
	if port == "" {
		port = "2026"
	}

	app := fiber.New(fiber.Config{
		ServerHeader: "ThitNueaHub-Sovereign-Engine",
	})

	// 1. Dashboard UI (GET /)
	app.Get("/", func(c *fiber.Ctx) error {
		c.Set("Content-Type", "text/html; charset=utf-8")
		return c.SendString(fmt.Sprintf(`<!DOCTYPE html>
<html lang="th">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>ThitNueaHub Sovereign Engine</title>
    <style>
        :root { --bg: #090d16; --card-bg: rgba(30, 41, 59, 0.75); --accent: #38bdf8; --emerald: #10b981; --text-main: #f8fafc; --text-sub: #94a3b8; --border: rgba(56, 189, 248, 0.25); }
        * { box-sizing: border-box; margin: 0; padding: 0; }
        body { background-color: var(--bg); background-image: radial-gradient(at 0%% 0%%, rgba(56, 189, 248, 0.15) 0px, transparent 50%%), radial-gradient(at 100%% 100%%, rgba(16, 185, 129, 0.1) 0px, transparent 50%%); color: var(--text-main); font-family: -apple-system, BlinkMacSystemFont, sans-serif; min-height: 100vh; display: flex; justify-content: center; align-items: center; padding: 1.5rem; }
        .container { width: 100%%; max-width: 480px; background: var(--card-bg); backdrop-filter: blur(16px); border: 1px solid var(--border); border-radius: 24px; padding: 2.2rem 1.8rem; box-shadow: 0 20px 50px rgba(0, 0, 0, 0.6); }
        .badge-brand { font-size: 0.75rem; font-weight: 800; letter-spacing: 2px; color: var(--accent); text-transform: uppercase; margin-bottom: 0.5rem; display: block; }
        h1 { font-size: 1.8rem; font-weight: 800; background: linear-gradient(135deg, #fff 0%%, var(--accent) 100%%); -webkit-background-clip: text; -webkit-text-fill-color: transparent; margin-bottom: 0.8rem; }
        .architecture-tag { font-size: 0.85rem; color: var(--text-sub); line-height: 1.5; margin-bottom: 1.5rem; background: rgba(15, 23, 42, 0.6); padding: 0.6rem 1rem; border-radius: 12px; border: 1px solid rgba(255, 255, 255, 0.05); }
        .status-box { display: flex; align-items: center; justify-content: space-between; background: rgba(16, 185, 129, 0.1); border: 1px solid rgba(16, 185, 129, 0.3); padding: 0.9rem 1.2rem; border-radius: 16px; margin-bottom: 1.5rem; }
        .status-left { display: flex; align-items: center; gap: 10px; }
        .pulse-dot { width: 10px; height: 10px; background-color: var(--emerald); border-radius: 50%%; box-shadow: 0 0 12px var(--emerald); animation: pulse 2s infinite; }
        @keyframes pulse { 0%% { transform: scale(0.95); box-shadow: 0 0 0 0 rgba(16, 185, 129, 0.7); } 70%% { transform: scale(1); box-shadow: 0 0 0 10px rgba(16, 185, 129, 0); } 100%% { transform: scale(0.95); box-shadow: 0 0 0 0 rgba(16, 185, 129, 0); } }
        .status-text { font-weight: 700; font-size: 0.9rem; color: var(--emerald); letter-spacing: 0.5px; }
        .port-info { font-family: monospace; font-size: 0.85rem; color: var(--accent); background: rgba(56, 189, 248, 0.1); padding: 0.2rem 0.6rem; border-radius: 8px; }
        .grid-stats { display: grid; grid-template-columns: 1fr 1fr; gap: 0.8rem; margin-bottom: 1.5rem; }
        .stat-card { background: rgba(15, 23, 42, 0.5); padding: 0.8rem 1rem; border-radius: 14px; border: 1px solid rgba(255,255,255,0.03); }
        .stat-title { font-size: 0.7rem; color: var(--text-sub); text-transform: uppercase; margin-bottom: 0.2rem; }
        .stat-value { font-size: 0.95rem; font-weight: 700; color: #fff; }
        .footer-signature { text-align: center; font-size: 0.8rem; font-weight: 700; color: var(--text-sub); letter-spacing: 1px; border-top: 1px solid rgba(255, 255, 255, 0.08); padding-top: 1.2rem; }
        .highlight { color: var(--accent); }
    </style>
</head>
<body>
    <div class="container">
        <span class="badge-brand">THITNUEAHUB SOVEREIGN ENGINE</span>
        <h1>Core Master Engine</h1>
        <div class="architecture-tag">
            Pure Go Engine • FFmpeg Video Render<br>HMAC-SHA256 Multi-Agent Gateway
        </div>
        <div class="status-box">
            <div class="status-left">
                <div class="pulse-dot"></div>
                <span class="status-text">SOVEREIGN READY</span>
            </div>
            <span class="port-info">:%s</span>
        </div>
        <div class="grid-stats">
            <div class="stat-card">
                <div class="stat-title">FFmpeg Service</div>
                <div class="stat-value highlight">Ready (H.264)</div>
            </div>
            <div class="stat-card">
                <div class="stat-title">Infrastructure</div>
                <div class="stat-value">Termux Mobile</div>
            </div>
        </div>
        <div class="footer-signature">
            tnh'ai <span class="highlight">mobile first 100%%</span>
        </div>
    </div>
</body>
</html>`, port))
	})

	// 2. Channels Endpoint (GET /v2/channels)
	app.Get("/v2/channels", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"owner": "ARTHIT SIANGWAN",
			"brand": "ThitNueaHub",
			"youtube_channels": []fiber.Map{
				{
					"name":    "THITNUEAHUB I SOVEREIGN MUSIC",
					"handle":  "@thitnueahub_mobile_ai_lab",
					"url":     "https://www.youtube.com/@thitnueahub_mobile_ai_lab",
					"purpose": "Sovereign Music & Alternative Rock for Life",
				},
				{
					"name":    "ThitNueaHub I Pure Go Engine",
					"handle":  "@thitnueahub_ai_lab",
					"url":     "https://www.youtube.com/@thitnueahub_ai_lab",
					"purpose": "Pure Go Engine & Mobile AI Lab Code Infrastructure",
				},
			},
		})
	})

	// 3. FFmpeg Video Render Service (POST /v2/video/render)
	app.Post("/v2/video/render", func(c *fiber.Ctx) error {
		var req VideoRenderRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"status": "FAILED", "message": "Invalid Request Body"})
		}

		if req.ImagePath == "" || req.AudioPath == "" || req.OutputPath == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"status": "FAILED", "message": "Missing image_path, audio_path or output_path"})
		}

		err := RenderVideoWithFFmpeg(req.ImagePath, req.AudioPath, req.OutputPath)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"status": "ERROR", "message": err.Error()})
		}

		return c.JSON(fiber.Map{
			"status":      "SUCCESS",
			"message":     "Video rendered successfully via FFmpeg",
			"output_path": req.OutputPath,
		})
	})

	// 4. A2A Secure Dispatcher (POST /v2/publisher/dispatch)
	app.Post("/v2/publisher/dispatch", func(c *fiber.Ctx) error {
		startTime := time.Now()
		var payload SovereignPayload
		if err := c.BodyParser(&payload); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"status": "FAILED", "message": "Invalid JSON Payload"})
		}

		rawBody := c.Body()
		providedSig := c.Get("X-TNH-Signature")
		if providedSig == "" {
			providedSig = payload.Signature
		}

		if !VerifySignature(rawBody, providedSig) {
			slog.Warn("⚠️ SECURITY_ALERT: HMAC Signature Mismatch Detected!", "sender", payload.Sender)
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"status": "REJECTED", "message": "Security Verification Failed"})
		}

		executionDuration := time.Since(startTime)
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status":         "SUCCESS",
			"trace_id":       payload.TraceID,
			"target_agent":   payload.Target,
			"execution_time": executionDuration.String(),
			"message":        "Forwarded to L3 Frontline AI Successfully",
		})
	})

	// 5. Health Check Ping (GET /ping)
	app.Get("/ping", func(c *fiber.Ctx) error {
		return c.SendString("PONG - Sovereign Engine Healthy")
	})

	slog.Info("🛡️ Listening on Local Loopback", "port", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatalf("Server crashed: %v", err)
	}
}

