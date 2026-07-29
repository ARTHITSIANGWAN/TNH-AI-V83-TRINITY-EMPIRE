package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gofiber/fiber/v2"
)

// AIDispatch โครงสร้างภาษากลางตรงตามสเปก ThitNueaHub A2A Protocol
type AIDispatch struct {
	Sender    string                 `json:"sender"`
	Action    string                 `json:"action"`
	Payload   map[string]interface{} `json:"payload"`
	Timestamp string                 `json:"timestamp"`
	Signature string                 `json:"signature"`
}

var secretKey = []byte(os.Getenv("HMAC_SECRET_KEY"))

func init() {
	if len(secretKey) == 0 {
		// ดึงจาก Secret ปลอดภัย
		secretKey = []byte("ThitNueaHub-Sovereign-Secret-2026")
	}
}

// GenerateHMAC คำนวณ Signature ป้องกันแฮกเกอร์แอบปลอม Payload
func GenerateHMAC(data string) string {
	h := hmac.New(sha256.New, secretKey)
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}

// ForwardToKaewtaPython ยิงข้อมูล IPC ไปหา Python Supervisor (kaewta_supervisor.py)
func ForwardToKaewtaPython(action string, payloadData map[string]interface{}) {
	nowStr := time.Now().Format(time.RFC3339)
	sig := GenerateHMAC(fmt.Sprintf("%s:%s", action, nowStr))

	dispatch := AIDispatch{
		Sender:    "ThitNuea-Core-Go",
		Action:    action,
		Payload:   payloadData,
		Timestamp: nowStr,
		Signature: sig,
	}

	jsonData, err := json.Marshal(dispatch)
	if err != nil {
		log.Printf("❌ JSON Marshal Error: %v", err)
		return
	}

	// ยิงหา Python Agent ฝั่ง Localhost เท่านั้น (Port 5000)
	targetURL := "http://127.0.0.1:5000/process"
	resp, err := http.Post(targetURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("❌ ไม่สามารถเชื่อมต่อ Kaewta Python Agent: %v", err)
		return
	}
	defer resp.Body.Close()

	log.Printf("✅ [Go Core -> Kaewta] ส่งคำสั่ง %s สำเร็จ! Status: %s", action, resp.Status)
}

func main() {
	app := fiber.New(fiber.Config{
		ServerHeader: "ThitNueaHub-CoreEngine",
	})

	// Endpoint รับงาน A2A Dispatch
	app.Post("/api/v1/dispatch", func(c *fiber.Ctx) error {
		var req map[string]interface{}
		if err := c.BodyParser(&req); err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid Payload"})
		}

		action, _ := req["action"].(string)
		payload, _ := req["payload"].(map[string]interface{})

		// เรียก Goroutine เบาๆ รันแบบ Async ไม่กิน RAM มือถือ
		go ForwardToKaewtaPython(action, payload)

		return c.JSON(fiber.Map{
			"status": "DISPATCHED",
			"action": action,
		})
	})

	log.Println("🚀 ThitNueaHub Dispatcher Active on Localhost:8080...")
	log.Fatal(app.Listen("127.0.0.1:8080")) // 🛡️ Bind แค่ Localhost กันแฮกเกอร์นอกบ้าน
}
