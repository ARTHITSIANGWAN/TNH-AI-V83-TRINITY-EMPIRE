package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// AIDispatch โครงสร้างภาษากลางสำหรับ A2A
type AIDispatch struct {
	Sender    string                 `json:"sender"`
	Action    string                 `json:"action"`
	Payload   map[string]interface{} `json:"payload"`
	Timestamp string                 `json:"timestamp"`
}

func sendCommandToBot(targetURL string, action string, data map[string]interface{}) {
	msg := AIDispatch{
		Sender:    "ThitNuea-Core-Go",
		Action:    action,
		Payload:   data,
		Timestamp: time.Now().Format(time.RFC3339),
	}

	jsonData, err := json.Marshal(msg)
	if err != nil {
		fmt.Printf("❌ ไม่สามารถแปลง JSON ได้: %v\n", err)
		return
	}

	// กำหนด Timeout เพื่อป้องกันระบบค้าง (Security Best Practice)
	client := &http.Client{Timeout: 10 * time.Second}
	
	req, err := http.NewRequest("POST", targetURL, bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("❌ สร้าง Request ไม่สำเร็จ: %v\n", err)
		return
	}

	req.Header.Set("Content-Type", "application/json")
	// ใส่ Header พิเศษเพื่อระบุตัวตนระบบ ThitNueaHub
	req.Header.Set("X-ThitNuea-Signature", "TNH-SECURE-A2A-2026")

	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("❌ เชื่อมต่อบอทไม่ได้: %v\n", err)
		return
	}
	defer resp.Body.Close()

	fmt.Printf("✅ ส่งคำสั่ง [%s] สำเร็จ! สถานะตอบกลับ: %s\n", action, resp.Status)
}

func main() {
	fmt.Println("🚀 ThitNueaHub Central Dispatcher Ready...")

	taskData := map[string]interface{}{
		"project":       "F-16 DEFENDER V.2",
		"analysis_type": "Human-like Probability",
	}

	// URL ของบอทปลายทาง (เช่น Python Flask/FastAPI Service)
	targetBotURL := "http://localhost:5000/process"

	sendCommandToBot(targetBotURL, "START_ANALYSIS", taskData)
}
