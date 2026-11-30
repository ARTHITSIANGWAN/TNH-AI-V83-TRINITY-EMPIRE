package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// AgentStatus โครงสร้างสถานะของ AI แต่ละโหนด
type AgentStatus struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Role        string `json:"role"`
	Status      string `json:"status"`       // IDLE, WORKING, DEPLOYING, ERROR
	CurrentStep string `json:"current_step"` // ขั้นตอนการทำงานปัจจุบัน
	Progress    int    `json:"progress"`     // เปอร์เซ็นต์ความคืบหน้า
	LastActive  string `json:"last_active"`
}

// SystemState ศูนย์รวมสถานะทั้งหมดของอาณาจักร ThitNueaHub
type SystemState struct {
	mu         sync.Mutex
	CoreStatus string                 `json:"core_status"`
	ActiveNode string                 `json:"active_node"`
	Agents     map[string]*AgentStatus `json:"agents"`
}

// อัปเดตชื่อโหนดหลักเป็น thitnueahub admin เรียบร้อยแล้ว
var state = SystemState{
	CoreStatus: "ONLINE - THITNUEAHUB ADMIN READY",
	ActiveNode: "CENTRAL_HUB",
	Agents: map[string]*AgentStatus{
		"THITNUEAHUB_ADMIN": {
			ID:          "THITNUEAHUB_ADMIN",
			Name:        "thitnueahub admin",
			Role:        "Central Commander & Strategic Control",
			Status:      "WORKING",
			CurrentStep: "Executing orchestrate.sh & Managing Spokes",
			Progress:    85,
		},
		"V6": {ID: "V6", Name: "V6 Mobile AI", Role: "Termux Client Engine", Status: "IDLE", CurrentStep: "Standby for admin commands", Progress: 100},
		"V7": {ID: "V7", Name: "V7 Curator", Role: "Data Filter & Scraper", Status: "WORKING", CurrentStep: "Cleaning duplicate logs", Progress: 40},
		"V5": {ID: "V5", Name: "V5 Gripen", Role: "Task Orchestrator", Status: "WORKING", CurrentStep: "Routing worker payloads", Progress: 90},
		"V4": {ID: "V4", Name: "V4 F16 Defender", Role: "Security Guard", Status: "IDLE", CurrentStep: "Auditing network conduits", Progress: 100},
		"V2": {ID: "V2", Name: "V2 Zero-Garbage", Role: "Cleanup Service", Status: "IDLE", CurrentStep: "Waiting for scheduled run", Progress: 100},
	},
}

func main() {
	// API Endpoint สำหรับดึงสถานะ Real-time
	http.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		state.mu.Lock()
		defer state.mu.Unlock()
		json.NewEncoder(w).Encode(state)
	})

	// Web Dashboard Route
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, htmlDashboardUI)
	})

	// จำลอง background worker อัปเดตสถานะความเคลื่อนไหว
	go simulateRealtimeWork()

	fmt.Println("==================================================")
	fmt.Println("🏰 THITNUEAHUB ADMIN - FULL-STACK OFFICE UI")
	fmt.Println("🚀 Dashboard Running at: http://localhost:8080")
	fmt.Println("==================================================")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("❌ Server Error: %v\n", err)
	}
}

func simulateRealtimeWork() {
	for {
		time.Sleep(2 * time.Second)
		state.mu.Lock()
		for _, agent := range state.Agents {
			if agent.Status == "WORKING" {
				agent.Progress += 10
				if agent.Progress > 100 {
					agent.Progress = 0
					agent.Status = "IDLE"
					agent.CurrentStep = "Task Completed - Standby"
				}
			} else if time.Now().Unix()%4 == 0 {
				agent.Status = "WORKING"
				agent.CurrentStep = "Executing Automated Routine Loop"
			}
			agent.LastActive = time.Now().Format("15:04:05")
		}
		state.mu.Unlock()
	}
}

// HTML/CSS/JS Dashboard UI อัปเดตการแสดงผล thitnueahub admin
const htmlDashboardUI = `
<!DOCTYPE html>
<html lang="th">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>ThitNueaHub Admin - Office HQ Control</title>
    <style>
        * { box-sizing: border-box; margin: 0; padding: 0; font-family: 'Segoe UI', monospace; }
        body { background-color: #0b0d19; color: #00f0ff; min-height: 100vh; display: flex; flex-direction: column; align-items: center; justify-content: center; padding: 20px; }
        h1 { text-shadow: 0 0 10px #00f0ff; margin-bottom: 20px; text-align: center; }
        
        .office-container { position: relative; width: 850px; height: 850px; border-radius: 50%; border: 2px dashed #00f0ff33; display: flex; align-items: center; justify-content: center; }
        .central-core { width: 300px; height: 300px; background: radial-gradient(circle, #1a2342 0%, #080a14 100%); border: 3px solid #00f0ff; border-radius: 20px; box-shadow: 0 0 30px #00f0ff88; display: flex; flex-direction: column; align-items: center; justify-content: center; text-align: center; padding: 15px; z-index: 10; }
        .core-title { font-size: 1.1rem; font-weight: bold; color: #fff; margin-bottom: 10px; }
        .core-status { font-size: 0.85rem; color: #39ff14; background: #000; padding: 6px 12px; border-radius: 5px; border: 1px solid #39ff14; text-shadow: 0 0 5px #39ff14; }
        
        .spoke-card { position: absolute; width: 190px; background: #121629; border: 1px solid #00f0ff66; border-radius: 12px; padding: 10px; box-shadow: 0 0 15px rgba(0,240,255,0.2); transition: all 0.3s; }
        .spoke-card.working { border-color: #ff007f; box-shadow: 0 0 20px #ff007f88; }
        .spoke-title { font-weight: bold; color: #fff; font-size: 0.88rem; margin-bottom: 4px; }
        .spoke-role { font-size: 0.72rem; color: #8a99ad; margin-bottom: 6px; }
        .spoke-step { font-size: 0.7rem; color: #00f0ff; height: 32px; overflow: hidden; background: #080a14; padding: 4px; border-radius: 4px; }
        .progress-bar { width: 100%; background: #222; height: 6px; border-radius: 3px; margin-top: 6px; overflow: hidden; }
        .progress-fill { height: 100%; background: #00f0ff; width: 0%; transition: width 0.5s; }
        .spoke-card.working .progress-fill { background: #ff007f; }

        /* ตำแหน่ง 8 ทิศทาง */
        .pos-top        { top: 20px; left: 330px; }
        .pos-top-right  { top: 120px; right: 40px; }
        .pos-right      { top: 350px; right: 10px; }
        .pos-bot-right  { bottom: 120px; right: 40px; }
        .pos-bot        { bottom: 20px; left: 330px; }
        .pos-bot-left   { bottom: 120px; left: 40px; }
        .pos-left       { top: 350px; left: 10px; }
        .pos-top-left   { top: 120px; left: 40px; }
    </style>
</head>
<body>
    <h1>👑 THITNUEAHUB ADMIN - OFFICE HQ CONTROL</h1>
    
    <div class="office-container">
        <!-- CENTRAL CORE -->
        <div class="central-core">
            <div class="core-title">⚡ CENTRAL HUB CONTROL</div>
            <div style="font-size:0.75rem; color:#aaa; margin-bottom:10px;">ระบบควบคุมสั่งการกลาง (Single Source of Truth)</div>
            <div id="core-status-text" class="core-status">INITIALIZING...</div>
            <div style="margin-top:15px; font-size:0.7rem; color:#00f0ff;" id="active-log">Monitoring nodes...</div>
        </div>

        <!-- SPOKE: THITNUEAHUB ADMIN -->
        <div id="card-THITNUEAHUB_ADMIN" class="spoke-card pos-top">
            <div class="spoke-title" style="color:#ffd700;">👑 thitnueahub admin</div>
            <div class="spoke-role">Central Strategic Commander</div>
            <div id="step-THITNUEAHUB_ADMIN" class="spoke-step">Standby</div>
            <div class="progress-bar"><div id="prog-THITNUEAHUB_ADMIN" class="progress-fill"></div></div>
        </div>

        <!-- SPOKES อื่นๆ -->
        <div id="card-V6" class="spoke-card pos-top-right">
            <div class="spoke-title">📱 V6 Mobile AI</div>
            <div class="spoke-role">Termux Engine</div>
            <div id="step-V6" class="spoke-step">Standby</div>
            <div class="progress-bar"><div id="prog-V6" class="progress-fill"></div></div>
        </div>

        <div id="card-V7" class="spoke-card pos-right">
            <div class="spoke-title">🔍 V7 Curator</div>
            <div class="spoke-role">Data Filter</div>
            <div id="step-V7" class="spoke-step">Standby</div>
            <div class="progress-bar"><div id="prog-V7" class="progress-fill"></div></div>
        </div>

        <div id="card-V5" class="spoke-card pos-bot-right">
            <div class="spoke-title">✈️ V5 Gripen</div>
            <div class="spoke-role">Orchestrator</div>
            <div id="step-V5" class="spoke-step">Standby</div>
            <div class="progress-bar"><div id="prog-V5" class="progress-fill"></div></div>
        </div>

        <div id="card-V4" class="spoke-card pos-bot">
            <div class="spoke-title">🛡️ V4 F16 Defender</div>
            <div class="spoke-role">Security Guard</div>
            <div id="step-V4" class="spoke-step">Standby</div>
            <div class="progress-bar"><div id="prog-V4" class="progress-fill"></div></div>
        </div>

        <div id="card-V2" class="spoke-card pos-bot-left">
            <div class="spoke-title">♻️ V2 Zero-Garbage</div>
            <div class="spoke-role">Cleanup Service</div>
            <div id="step-V2" class="spoke-step">Standby</div>
            <div class="progress-bar"><div id="prog-V2" class="progress-fill"></div></div>
        </div>
    </div>

    <script>
        async function fetchStatus() {
            try {
                const res = await fetch('/api/status');
                const data = await res.json();
                
                document.getElementById('core-status-text').innerText = data.core_status;
                
                let activeTasks = [];
                for (let key in data.agents) {
                    const agent = data.agents[key];
                    const card = document.getElementById('card-' + key);
                    const stepText = document.getElementById('step-' + key);
                    const prog = document.getElementById('prog-' + key);
                    
                    if (card) {
                        stepText.innerText = "[" + agent.status + "] " + agent.current_step;
                        prog.style.width = agent.progress + "%";
                        
                        if (agent.status === "WORKING") {
                            card.classList.add('working');
                            activeTasks.push(agent.name + " -> " + agent.current_step);
                        } else {
                            card.classList.remove('working');
                        }
                    }
                }
                
                document.getElementById('active-log').innerText = activeTasks.length > 0 ? "🔥 " + activeTasks[0] : "🟢 All systems idle";
            } catch (e) {
                console.error("Sync error", e);
            }
        }

        setInterval(fetchStatus, 1000);
        fetchStatus();
    </script>
</body>
</html>
`
