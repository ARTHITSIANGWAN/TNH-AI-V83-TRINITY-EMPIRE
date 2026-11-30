package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"time"
)

// โครงสร้างคำสั่งกระจายงานไปยัง Spoke
type SpokeCommand struct {
	SpokeTarget string `json:"spoke_target"`
	Action      string `json:"action"`
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8010"
	}

	fmt.Println("==================================================")
	fmt.Println("🏰 TNH.AI ORCHESTRA | GO ENGINE HQ (V83 FORTRESS)")
	fmt.Println("==================================================")

	http.HandleFunc("/orchestrate/distribute", handleDistribute)
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ONLINE", "fortress":"V83_PRIVATE_HQ", "mode":"BULKHEAD_ISOLATED"}`))
	})

	log.Printf("⚡ V83 Fortress Core listening on http://127.0.0.1:%s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("❌ Core Engine Error: %v", err)
	}
}

func handleDistribute(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	spoke := r.URL.Query().Get("spoke")
	if spoke == "" {
		spoke = "V7_CURATOR"
	}

	log.Printf("📡 [V83 Core] Triggering distribute.sh for Spoke: %s", spoke)

	// เรียกใช้ distribute.sh ในการกระจายสัญญาณไปยัง Public Spoke
	cmd := exec.Command("bash", "./scripts/distribute.sh", spoke)
	output, err := cmd.CombinedOutput()

	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		log.Printf("❌ Distribution Failed: %v\nOutput: %s", err, string(output))
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf(`{"success":false, "error":"%v", "log":%q}`, err, string(output))))
		return
	}

	log.Printf("✅ Distribution Success for Spoke: %s", spoke)
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(fmt.Sprintf(`{"success":true, "spoke":%q, "log":%q}`, spoke, string(output))))
}

