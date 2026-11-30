package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

// AIDispatch โครงสร้างภาษากลางสำหรับ A2A (Agent-to-Agent Communication)
type AIDispatch struct {
	JobID     string                 `json:"job_id"`
	Sender    string                 `json:"sender"`
	Target    string                 `json:"target"`
	Action    string                 `json:"action"`
	Payload   map[string]interface{} `json:"payload"`
	Timestamp string                 `json:"timestamp"`
}

func sendCommandToBot(targetURL string, busBackupURL string, action string, targetBot string, data map[string]interface{}) {
	jobID := fmt.Sprintf("JOB-A2A-%d", time.Now().UnixNano())
	
	msg := AIDispatch{
		JobID:     jobID,
		Sender:    "ThitNuea-Core-V83-Go",
		Target:    targetBot,
		Action:    action,
		Payload:   data,
		Timestamp: time.Now().Format(time.RFC3339),
	}

	jsonData, err := json.Marshal(msg)
	if err != nil {
		log.Printf("❌ ไม่สามารถแปลง JSON ได้: %v\n", err)
		return
	}

	client := &http.Client{Timeout: 5 * time.Second}

	// 1. ลองส่งคำสั่งไปยัง Target Bot โดยตรง
	req, err := http.NewRequest("POST", targetURL, bytes.NewBuffer(jsonData))
	if err == nil {
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-ThitNuea-Signature", "TNH-SECURE-A2A-2026")

		resp, err := client.Do(req)
		if err == nil {
			defer resp.Body.Close()
			if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusCreated {
				fmt.Printf("✅ [Direct Dispatch] ส่งคำสั่ง [%s] ไปยัง %s สำเร็จ! สถานะ: %s\n", action, targetURL, resp.Status)
				return
			}
		}
	}

	// 2. หากเชื่อมต่อ Direct Bot ไม่สำเร็จ ให้ Fallback ดันเข้า TNH Local Job Bus (Port 8010)
	log.Printf("⚠️ Direct Dispatch ไปยัง %s ไม่สำเร็จ! กำลังส่งเข้า Backup Job Bus (%s)...\n", targetURL, busBackupURL)
	
	busReq, err := http.NewRequest("POST", busBackupURL, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Printf("❌ สร้าง Request สำหรับ Backup Bus ไม่สำเร็จ: %v\n", err)
		return
	}

	busReq.Header.Set("Content-Type", "application/json")
	busReq.Header.Set("X-ThitNuea-Signature", "TNH-SECURE-A2A-2026")

	busResp, err := client.Do(busReq)
	if err != nil {
		log.Printf("❌ ไม่สามารถเชื่อมต่อ Backup Job Bus ได้: %v\n", err)
		return
	}
	defer busResp.Body.Close()

	body, _ := io.ReadAll(busResp.Body)
	fmt.Printf("💾 [Fallback Bus] บันทึกงาน %s ลง Local Bus สำเร็จ! ตอบกลับ: %s\n", jobID, string(body))
}

func main() {
	fmt.Println("==================================================")
	fmt.Println("🚀 ThitNueaHub Central Dispatcher Engine (V83 HQ)")
	fmt.Println("==================================================")

	taskData := map[string]interface{}{
		"project":       "F-16 DEFENDER V.2",
		"analysis_type": "Human-like Probability",
		"requested_by":  "V83_Trinity_Commander",
	}

	// กำหนด URL ปลายทาง และ URL ของ Backup Job Bus (Port 8010)
	targetBotURL := os.Getenv("TARGET_BOT_URL")
	if targetBotURL == "" {
		targetBotURL = "http://127.0.0.1:5000/process" // Default Python Service Target
	}

	busBackupURL := os.Getenv("BUS_BACKUP_URL")
	if busBackupURL == "" {
		busBackupURL = "http://127.0.0.1:8010/jobs" // Local Bus Engine
	}

	// ทดสอบส่งคำสั่ง
	sendCommandToBot(targetBotURL, busBackupURL, "START_ANALYSIS", "L4_PLAI_THONG", taskData)
}

