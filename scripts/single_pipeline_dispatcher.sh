#!/bin/bash

# ==============================================================================
# THITNUEAHUB ADMIN - SINGLE PIPELINE DISPATCHER
# วัตถุประสงค์: บังคับรับคำสั่งทางเดียว ป้องกันระบบรันซ้อนกันระหว่างโปรเจกต์
# ==============================================================================

LOCK_FILE="/tmp/tnh_orchestra_pipeline.lock"
LOG_FILE="./pipeline_execution.log"

# ฟังก์ชั่นบันทึก Log พร้อมเวลา
log_message() {
    echo "[$(date '+%Y-%m-%d %H:%M:%S')] $1" | tee -a "$LOG_FILE"
}

# 1. ตรวจสอบการรันซ้อน (Lock Control)
if [ -f "$LOCK_FILE" ]; then
    PID=$(cat "$LOCK_FILE")
    log_message "❌ ERROR: Pipeline กำลังทำงานอยู่โดย Process PID: $PID"
    log_message "⚠️ ข้ามการทำงานเพื่อป้องกันระบบชนกัน (System Conflict Prevented)"
    exit 1
fi

# สร้าง Lock File เมื่อเริ่มรัน
echo $$ > "$LOCK_FILE"

# เคลียร์ Lock File อัตโนมัติเมื่อ Script ทำงานเสร็จสิ้นหรือโดนยกเลิก
trap 'rm -f "$LOCK_FILE"; log_message "🔓 Pipeline Unlocked."; exit' INT TERM EXIT

# 2. ตรวจสอบ Argument (โปรเจกต์ที่ต้องการยิง)
TARGET_PROJECT=$1

if [ -z "$TARGET_PROJECT" ]; then
    log_message "⚠️ ไม่ได้ระบุชื่อโปรเจกต์! รูปแบบการใช้งาน: ./scripts/single_pipeline_dispatcher.sh <project_name>"
    log_message "ตัวอย่างโปรเจกต์: thitnueahub-admin | orchestra | fetcher | evolution-setup"
    exit 1
fi

log_message "🚀 [START] เริ่มต้นกระจายคำสั่งทางเดียวสำหรับโปรเจกต์: $TARGET_PROJECT"

# 3. กระจายคำสั่งตามขั้นตอนแบบ Sequential (ไม่รันพร้อมกัน)
case $TARGET_PROJECT in
    "thitnueahub-admin")
        log_message "➡️ STEP 1: ล้างข้อมูลชั่วคราวด้วย clean_5s.sh..."
        [ -f "./scripts/clean_5s.sh" ] && bash ./scripts/clean_5s.sh
        
        log_message "➡️ STEP 2: ตรวจสอบความปลอดภัยด้วย secure_guard.sh..."
        [ -f "./scripts/secure_guard.sh" ] && bash ./scripts/secure_guard.sh
        
        log_message "➡️ STEP 3: บิวด์และกระจายโค้ดไปยัง Admin Node..."
        go build -o bin/thitnueahub-admin ./cmd/thitnueahub-admin/main.go
        ;;

    "orchestra")
        log_message "➡️ STEP 1: รัน Orchestration Pipeline..."
        [ -f "./scripts/orchestrate.sh" ] && bash ./scripts/orchestrate.sh
        ;;

    "fetcher")
        log_message "➡️ STEP 1: ดึงข้อมูลและอัปเดต Benchmark..."
        [ -f "./scripts/update_benchmark.sh" ] && bash ./scripts/update_benchmark.sh
        go build -o bin/fetcher ./cmd/fetcher/main.go
        ;;

    *)
        log_message "⚡ กระจายคำสั่งทั่วไปสำหรับโปรเจกต์: $TARGET_PROJECT"
        if [ -f "./scripts/push_batch.sh" ]; then
            bash ./scripts/push_batch.sh "$TARGET_PROJECT"
        fi
        ;;
esac

log_message "✅ [SUCCESS] ทำงานเสร็จสิ้นสำหรับโปรเจกต์: $TARGET_PROJECT"
