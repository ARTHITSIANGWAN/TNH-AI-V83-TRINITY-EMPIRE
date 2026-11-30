package main

import (
	"fmt"
	"log/slog"
	"os"
	"os/exec"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logger.Info("starting thitnueahub-admin workspace purification...")

	// 1. เคลียร์ Git Index ที่ซ้อนทับกันอยู่
	if err := exec.Command("git", "rm", "-r", "--cached", "tmp_empire_sync").Run(); err != nil {
		logger.Warn("tmp_empire_sync already cleaned or not tracked")
	}

	// 2. ลบโฟลเดอร์ขยะที่ตกค้างใน Root
	targets := []string{"tmp_empire_sync", ".restore_backup"}
	for _, target := range targets {
		if err := os.RemoveAll(target); err != nil {
			logger.Error("failed to remove target", slog.String("target", target))
		} else {
			logger.Info("removed stray target successfully", slog.String("target", target))
		}
	}

	// 3. รีเซ็ตสถานะ Git ให้กลับมาเป็นค่าตั้งต้นที่ปลอดภัย
	if err := exec.Command("git", "reset", "--hard", "HEAD").Run(); err != nil {
		logger.Error("git reset failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	logger.Info("thitnueahub-admin workspace is now clean, lean, and 100% synchronized!")
}

