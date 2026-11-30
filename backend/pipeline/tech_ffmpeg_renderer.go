// Project Name: TNH-AI-V83-TRINITY-EMPIRE
// Folder Path: /backend/pipeline/
// File Name: tech_ffmpeg_renderer.go

package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// TechRenderJob โครงสร้างข้อมูลงานเรนเดอร์สำหรับช่อง YouTube โค้ด
type TechRenderJob struct {
	JobID      string `json:"job_id"`
	ImagePath  string `json:"image_path"`  // ภาพหน้าปก/สไลด์โค้ด (.png)
	AudioPath  string `json:"audio_path"`  // เสียงพากย์ TTS / บรรยาย (.wav หรือ .mp3)
	OutputDir  string `json:"output_dir"`  // โฟลเดอร์ปลายทางแยกเฉพาะช่อง Tech
	RenderMode string `json:"render_mode"` // "16:9" หรือ "9:16"
}

func main() {
	// ตัวอย่างการกำหนดค่า Job สำหรับรันทดสอบบน Termux
	homeDir, _ := os.UserHomeDir()
	job := TechRenderJob{
		JobID:      "TECH_EP01_FAIL_CLOSED",
		ImagePath:  filepath.Join(homeDir, "media_tech/input/slide_code.png"),
		AudioPath:  filepath.Join(homeDir, "media_tech/input/voiceover.wav"),
		OutputDir:  filepath.Join(homeDir, "media_tech/output"),
		RenderMode: "9:16", // เปลี่ยนเป็น "16:9" สำหรับคลิปยาวหลัก
	}

	if err := RunTechFFmpegPipeline(job); err != nil {
		fmt.Printf("[HALT - FAIL-CLOSED] ระบบหยุดการทำงานทันที: %v\n", err)
		os.Exit(1)
	}
}

// RunTechFFmpegPipeline ตรวจสอบความพร้อมและสั่งเรนเดอร์วิดีโอด้วย FFmpeg แบบ Native
func RunTechFFmpegPipeline(job TechRenderJob) error {
	// 1. Fail-Closed Gate: ตรวจสอบไฟล์ต้นฉบับก่อนเริ่มงาน (ห้ามเดา/ห้ามข้าม)
	if _, err := os.Stat(job.ImagePath); os.IsNotExist(err) {
		return fmt.Errorf("ไม่พบไฟล์ภาพต้นฉบับที่ %s", job.ImagePath)
	}
	if _, err := os.Stat(job.AudioPath); os.IsNotExist(err) {
		return fmt.Errorf("ไม่พบไฟล์เสียงบรรยายที่ %s", job.AudioPath)
	}

	if err := os.MkdirAll(job.OutputDir, 0755); err != nil {
		return fmt.Errorf("สร้างโฟลเดอร์ Output ไม่สำเร็จ: %w", err)
	}

	// 2. กำหนดสัดส่วนภาพ (16:9 สำหรับคลิปหลัก / 9:16 สำหรับ Shorts)
	var scaleFilter string
	var suffix string
	switch job.RenderMode {
	case "16:9":
		scaleFilter = "scale=1920:1080:force_original_aspect_ratio=decrease,pad=1920:1080:(ow-iw)/2:(oh-ih)/2:color=#0D1117,format=yuv420p"
		suffix = "16x9_master"
	case "9:16":
		scaleFilter = "scale=1080:1920:force_original_aspect_ratio=decrease,pad=1080:1920:(ow-iw)/2:(oh-ih)/2:color=#0D1117,format=yuv420p"
		suffix = "9x16_shorts"
	default:
		return fmt.Errorf("ไม่รองรับสัดส่วนภาพ: %s (ใช้ได้เฉพาะ 16:9 หรือ 9:16)", job.RenderMode)
	}

	outputFile := filepath.Join(job.OutputDir, fmt.Sprintf("%s_%s.mp4", job.JobID, suffix))

	// 3. ตั้งเวลา Timeout ป้องกันโปรเซสค้างกินแบตบนมือถือ (สูงสุด 10 นาที)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	// 4. คำสั่ง FFmpeg สูตร Mobile-First (ภาพนิ่งคมชัดสูง + ประหยัด CPU ด้วย -tune stillimage และ -preset veryfast)
	args := []string{
		"-y",
		"-loop", "1",
		"-framerate", "2", // ใช้ 2 fps สำหรับสไลด์โค้ดเพื่อลดภาระ CPU บน Termux
		"-i", job.ImagePath,
		"-i", job.AudioPath,
		"-vf", scaleFilter,
		"-c:v", "libx264",
		"-tune", "stillimage",
		"-preset", "veryfast",
		"-crf", "20", // คมชัดสูง ตัวหนังสือโค้ดไม่แตก
		"-c:a", "aac",
		"-b:a", "192k",
		"-shortest",
		"-movflags", "+faststart",
		outputFile,
	}

	fmt.Printf("🚀 [tnh_ai] กำลังเรนเดอร์ช่อง YouTube โค้ด (%s) -> %s\n", job.RenderMode, outputFile)

	cmd := exec.CommandContext(ctx, "ffmpeg", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("FFmpeg เรนเดอร์ล้มเหลว: %w", err)
	}

	fmt.Printf("✅ [SUCCESS] เรนเดอร์เสร็จสมบูรณ์: %s\n", outputFile)
	return nil
}
