package core

import "time"

func GetCurrentState() SystemState {
	return SystemState{
		Status:    "Operational",
		Version:   "v83-trinity",
		Timestamp: time.Now().Format(time.RFC3339),
	}
}
