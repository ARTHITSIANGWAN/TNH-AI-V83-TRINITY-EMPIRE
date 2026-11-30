// Project Name: ThitNueaHub-Core-Master
// Folder Path: /backend/core/
// File Name: webhook_handler.go

package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
)

type LineWebhookPayload struct {
	Events []LineEvent `json:"events"`
}

type LineEvent struct {
	Type       string      `json:"type"`
	ReplyToken string      `json:"replyToken"`
	Source     LineSource  `json:"source"`
	Message    LineMessage `json:"message"`
	Timestamp  int64       `json:"timestamp"`
}

type LineSource struct {
	Type   string `json:"type"`
	UserID string `json:"userId"`
}

type LineMessage struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Text string `json:"text"`
}

type LineReplyRequest struct {
	ReplyToken string        `json:"replyToken"`
	Messages   []LineTextMessage `json:"messages"`
}

type LineTextMessage struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// VerifyLineSignature ตรวจสอบ Signature ป้องกันการปลอมแปลง Request
func VerifyLineSignature(channelSecret []byte, body []byte, signature string) bool {
	mac := hmac.New(sha256.New, channelSecret)
	mac.Write(body)
	expectedSig := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	return expectedSig == signature
}

// SendLineReply ยิงข้อความตอบกลับไปยัง LINE Messaging API
func SendLineReply(replyToken string, replyText string) error {
	accessToken := os.Getenv("LINE_CHANNEL_ACCESS_TOKEN")
	if accessToken == "" {
		slog.Warn("⚠️ ไม่พบ LINE_CHANNEL_ACCESS_TOKEN ใน environment variables")
		return fmt.Errorf("missing access token")
	}

	replyPayload := LineReplyRequest{
		ReplyToken: replyToken,
		Messages: []LineTextMessage{
			{
				Type: "text",
				Text: replyText,
			},
		},
	}

	jsonBytes, err := json.Marshal(replyPayload)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", "https://api.line.me/v2/bot/message/reply", bytes.NewBuffer(jsonBytes))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+accessToken)

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		slog.Error("❌ ยิงตอบกลับ LINE ล้มเหลว", "err", err)
		return err
	}
	defer resp.Body.Close()

	slog.Info("✅ ตอบกลับ LINE สำเร็จ", "status", resp.Status)
	return nil
}

// HandleLineWebhook จัดการ Webhook ขาเข้าจาก LINE OA
func HandleLineWebhook(c *fiber.Ctx) error {
	channelSecret := os.Getenv("LINE_CHANNEL_SECRET")
	if channelSecret != "" {
		sig := c.Get("X-Line-Signature")
		if !VerifyLineSignature([]byte(channelSecret), c.Body(), sig) {
			slog.Warn("🚨 [LINE Security] Signature ไม่ถูกต้อง", "ip", c.IP())
			return c.Status(fiber.StatusUnauthorized).SendString("Unauthorized")
		}
	}

	var payload LineWebhookPayload
	if err := c.BodyParser(&payload); err != nil {
		return c.Status(fiber.StatusBadRequest).SendString("Bad Request")
	}

	for _, event := range payload.Events {
		if event.Type == "message" && event.Message.Type == "text" {
			slog.Info("📩 [LINE Input]", "user_id", event.Source.UserID, "text", event.Message.Text)

			// ข้อความตอบกลับอัตโนมัติยืนยันสถานะเซิร์ฟเวอร์
			replyMsg := fmt.Sprintf("🟢 [ThitNueaHub Core Engine]\nได้รับข้อความ: \"%s\"\nสถานะ: ประมวลผลผ่าน Go Core (:2026) เรียบร้อยแล้วเจ้า!", event.Message.Text)
			
			// ยิงตอบกลับทันทีผ่าน Reply Token
			go SendLineReply(event.ReplyToken, replyMsg)
		}
	}

	return c.SendStatus(fiber.StatusOK)
}
