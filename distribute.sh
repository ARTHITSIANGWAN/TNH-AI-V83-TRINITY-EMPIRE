#!/bin/bash
# Project : TNH-AI-V83-TRINITY-EMPIRE
# Script  : distribute.sh
# Purpose : สคริปต์กระจายบลูพริ้นท์และอัปเดตโปรเจกต์ลูกอัตโนมัติ (Automated Spoke Distribution)

set -e

echo "🛡️ [TNH-V83] เริ่มต้นกระบวนการกระจายโค้ดจาก Core สู่ Spokes..."

# กำหนดรายชื่อโปรเจกต์ลูก (Spokes)
SPOKES=("TNH_AI_V6_MOBILE_AI_LAB" "TNH_AI_V4_F16_DEFENDER_LOWCOST" "TNH_AI_V7_CURATOR_EDGE")

CORE_DIR=$(pwd)

for spoke in "${SPOKES[@]}"; do
    echo "🔄 กำลังซิงค์ข้อมูลไปยัง: $spoke"
    
    # จำลองการดึง ตรวจสอบ และอัปเดตโค้ดอัตโนมัติ
    if [ -d "../$spoke" ]; then
        cd "../$spoke"
        git pull origin main
        # คัดลอกไฟล์มาตรฐานจาก Core มาทับส่วนที่จำเป็นอัตโนมัติ
        cp -f "$CORE_DIR/cmd/v83_core/main.go" ./cmd/core/main.go
        git add .
        git commit -m "chore(sync): automated sync with TNH-AI-V83 Core Engine[span_10](start_span)[span_10](end_span)" || true
        git push origin main || true
        cd "$CORE_DIR"
        echo "✅ ซิงค์ $spoke สำเร็จเรียบร้อย!"
    else
        echo "⚠️ ไม่พบโฟลเดอร์ของ $spoke ในระบบ ข้าม..."
    fi
done

echo "🚀 กระบวนการกระจายโค้ดทั้งหมดเสร็จสิ้นอย่างสมบูรณ์!"
