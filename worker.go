package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Task โครงสร้างข้อมูลสำหรับแต่ละงานในคิว
type Task struct {
	ID      int    `json:"id"`
	Payload string `json:"payload"`
}

// Worker สถาปัตยกรรมตัวจัดการงานแบบ Concurrent
func Worker(id int, tasks <-chan Task, wg *sync.WaitGroup) {
	defer wg.Done()
	for task := range tasks {
		fmt.Printf("[Worker #%d] กำลังประมวลผลงาน ID: %d | เนื้อหา: %s\n", id, task.ID, task.Payload)
		
		// จำลองการประมวลผลงาน (เช่น การยิง API หรือโพสต์อัตโนมัติ)
		time.Sleep(500 * time.Millisecond)
		
		fmt.Printf("[Worker #%d] ทำงาน ID: %d สำเร็จเรียบร้อย\n", id, task.ID)
	}
}

// SaveExecutionLog บันทึกผลลัพธ์ลงไฟล์ Local โดยจัดการสิทธิ์อย่างปลอดภัย
func SaveExecutionLog(filename string, data interface{}) error {
	absPath, err := filepath.Abs(filename)
	if err != nil {
		return fmt.Errorf("ไม่สามารถแปลงพาธไฟล์ได้: %v", err)
	}

	dir := filepath.Dir(absPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("ไม่สามารถสร้างโฟลเดอร์ได้: %v", err)
	}

	fileData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("ไม่สามารถแปลงข้อมูลเป็น JSON ได้: %v", err)
	}

	err = os.WriteFile(absPath, fileData, 0644)
	if err != nil {
		return fmt.Errorf("ไม่มีสิทธิ์เขียนไฟล์ลง Local (Permission Denied): %v", err)
	}

	return nil
}

func main() {
	fmt.Println("--- เริ่มต้นระบบ Scalable Go Worker Engine ---")

	// กำหนดจำนวน Worker (ระดับการสเกลตามต้องการ เช่น 3 Workers)
	numWorkers := 3
	tasks := make(chan Task, 10)
	var wg sync.WaitGroup

	// เปิดการทำงานของ Workers
	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go Worker(i, tasks, &wg)
	}

	// จำลองการสร้างงานเข้าคิว (Queue)
	totalTasks := 5
	for j := 1; j <= totalTasks; j++ {
		tasks <- Task{
			ID:      j,
			Payload: fmt.Sprintf("ข้อมูลอัตโนมัติรอบที่ %d", j),
		}
	}
	close(tasks)

	// รอให้ทุก Worker ทำงานจนเสร็จสิ้น
	wg.Wait()
	fmt.Println("--- งานทั้งหมดถูกประมวลผลเสร็จสิ้นสมบูรณ์ ---")

	// บันทึก Log การทำงานลงไฟล์ Local
	logData := map[string]interface{}{
		"status":      "success",
		"total_tasks": totalTasks,
		"timestamp":   time.Now().Format(time.RFC3339),
	}

	err := SaveExecutionLog("./logs/execution_report.json", logData)
	if err != nil {
		fmt.Printf("เกิดข้อผิดพลาดในการบันทึก Log: %v\n", err)
		return
	}

	fmt.Println("บันทึกรายงานผลการทำงานลงไฟล์สำเร็จ!")
}
