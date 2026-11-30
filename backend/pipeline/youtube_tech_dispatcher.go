// Project Name: TNH-AI-V83-TRINITY-EMPIRE
// Folder Path: /backend/pipeline/
// File Name: youtube_tech_dispatcher.go

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
)

// TechUploadConfig โครงสร้างข้อมูลสำหรับยิงอัปโหลดเฉพาะช่อง YouTube โค้ด
type TechUploadConfig struct {
	VideoPath       string   `json:"video_path"`
	Title           string   `json:"title"`
	Description     string   `json:"description"`
	Tags            []string `json:"tags"`
	PublishAtISO    string   `json:"publish_at_iso"`    // เช่น "2026-11-15T19:00:00+07:00" (เว้นว่างไว้ถ้าต้องการพักเป็น Private)
	ClientSecretRef string   `json:"client_secret_ref"` // พาธใน ~/.tnh_secrets/
	TokenCacheRef   string   `json:"token_cache_ref"`   // พาธเก็บ OAuth2 Refresh Token เฉพาะช่อง Tech
}

// UploadTechVideoToYouTube อัปโหลดวิดีโอเข้าช่อง Tech ในโหมด Private / Scheduled เท่านั้น
func UploadTechVideoToYouTube(ctx context.Context, cfg TechUploadConfig) (string, error) {
	// 1. Fail-Closed Gate: ตรวจสอบไฟล์วิดีโอและไฟล์ Secret ก่อนเริ่มเชื่อมต่อ API
	info, err := os.Stat(cfg.VideoPath)
	if os.IsNotExist(err) || info.Size() == 0 {
		return "", fmt.Errorf("ไม่พบไฟล์วิดีโอหรือไฟล์ว่างเปล่า: %s", cfg.VideoPath)
	}
	if _, err := os.Stat(cfg.ClientSecretRef); os.IsNotExist(err) {
		return "", fmt.Errorf("ไม่พบไฟล์ OAuth Client Secret ที่ %s", cfg.ClientSecretRef)
	}

	// 2. โหลด OAuth2 Config และ Token เฉพาะช่อง Tech (Channel Isolation)
	secretBytes, err := os.ReadFile(cfg.ClientSecretRef)
	if err != nil {
		return "", fmt.Errorf("อ่านไฟล์ Client Secret ล้มเหลว: %w", err)
	}

	oauthCfg, err := google.ConfigFromJSON(secretBytes, youtube.YoutubeUploadScope)
	if err != nil {
		return "", fmt.Errorf("โครงสร้าง Client Secret ไม่ถูกต้อง: %w", err)
	}

	client, err := getAuthenticatedClient(ctx, oauthCfg, cfg.TokenCacheRef)
	if err != nil {
		return "", fmt.Errorf("ยืนยันตัวตน YouTube API ไม่สำเร็จ: %w", err)
	}

	ytService, err := youtube.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return "", fmt.Errorf("สร้าง YouTube Service ไม่สำเร็จ: %w", err)
	}

	// 3. บังคับสถานะ PrivacyStatus = "private" เสมอ (ห้ามยิง Public ตรงโดยเด็ดขาด)
	status := &youtube.VideoStatus{
		PrivacyStatus:           "private",
		SelfDeclaredMadeForKids: false,
	}

	// หากระบุเวลา publishAt ให้ตรวจสอบรูปแบบ RFC3339 / ISO-8601
	if cfg.PublishAtISO != "" {
		if _, err := time.Parse(time.RFC3339, cfg.PublishAtISO); err != nil {
			return "", fmt.Errorf("รูปแบบเวลา publishAt ไม่ถูกต้อง (ต้องเป็น ISO-8601 เช่น 2026-11-15T19:00:00+07:00): %w", err)
		}
		status.PublishAt = cfg.PublishAtISO
	}

	video := &youtube.Video{
		Snippet: &youtube.VideoSnippet{
			Title:       cfg.Title,
			Description: cfg.Description,
			Tags:        cfg.Tags,
			CategoryId:  "28", // 28 = Science & Technology (ล็อกหมวดหมู่สายโค้ด)
		},
		Status: status,
	}

	file, err := os.Open(cfg.VideoPath)
	if err != nil {
		return "", fmt.Errorf("เปิดไฟล์วิดีโอไม่สำเร็จ: %w", err)
	}
	defer file.Close()

	fmt.Printf("📤 [L6-DISPATCHER] กำลังอัปโหลดเข้าช่อง YouTube โค้ด (โหมด Private): %s\n", filepath.Base(cfg.VideoPath))

	call := ytService.Videos.Insert([]string{"snippet", "status"}, video)
	res, err := call.Media(file).Context(ctx).Do()
	if err != nil {
		return "", fmt.Errorf("อัปโหลดไปยัง YouTube API ล้มเหลว: %w", err)
	}

	return res.Id, nil
}

// getAuthenticatedClient โหลด Token จาก ~/.tnh_secrets หรือขอสิทธิ์ครั้งแรกผ่าน CLI (Out-of-band / Localhost)
func getAuthenticatedClient(ctx context.Context, config *oauth2.Config, tokenFile string) (*http.Client, error) {
	tokBytes, err := os.ReadFile(tokenFile)
	if err == nil {
		var tok oauth2.Token
		if jsonErr := json.Unmarshal(tokBytes, &tok); jsonErr == nil {
			return config.Client(ctx, &tok), nil
		}
	}

	// กรณียังไม่มี Token (รันครั้งแรกบน Termux เพื่อผูกบัญชีช่อง Tech)
	config.RedirectURL = "http://localhost:8085"
	authURL := config.AuthCodeURL("state-tnh-tech", oauth2.AccessTypeOffline, oauth2.ApprovalForce)
	fmt.Printf("\n🔐 [FIRST-TIME AUTH] เปิดลิงก์นี้ในเบราว์เซอร์เพื่ออนุญาตสิทธิ์ช่อง YouTube โค้ด:\n%v\n\n", authURL)
	fmt.Print("วางรหัส Authorization Code (พารามิเตอร์ code= จาก URL ปลายทาง) แล้วกด Enter: ")

	var authCode string
	if _, err := fmt.Scan(&authCode); err != nil {
		return nil, fmt.Errorf("รับค่า Authorization Code ล้มเหลว: %w", err)
	}

	tok, err := config.Exchange(ctx, authCode)
	if err != nil {
		return nil, fmt.Errorf("แลกเปลี่ยน Token ล้มเหลว: %w", err)
	}

	// บันทึก Token ลงพื้นที่ปลอดภัย ~/.tnh_secrets สิทธิ์ 600
	saveBytes, _ := json.MarshalIndent(tok, "", "  ")
	if err := os.WriteFile(tokenFile, saveBytes, 0600); err != nil {
		return nil, fmt.Errorf("บันทึกไฟล์ Token ไม่สำเร็จ: %w", err)
	}

	return config.Client(ctx, tok), nil
}
