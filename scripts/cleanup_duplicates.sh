#!/bin/bash

# ==============================================================================
# TNH REPOSITORY CLEANUP SCRIPT (Zero-Garbage Enforcement)
# ==============================================================================

echo "🧹 กำลังตรวจสอบและทำความสะอาดโครงสร้างไฟล์ซ้ำซ้อน..."

# 1. ลบโฟลเดอร์พักข้อมูลซิงค์ชั่วคราว (tmp_empire_sync)
if [ -d "tmp_empire_sync" ]; then
    echo "🗑️ กำลังลบโฟลเดอร์ขยะซิงค์: tmp_empire_sync"
    rm -rf tmp_empire_sync
    echo "✅ ลบ tmp_empire_sync เรียบร้อยแล้ว"
else
    echo "ℹ️ ไม่พบโฟลเดอร์ tmp_empire_sync"
fi

# 2. เพิ่ม tmp_empire_sync ลงใน .gitignore เพื่อป้องกันการ Commit เข้ามาอีกในอนาคต
if ! grep -q "tmp_empire_sync" .gitignore 2>/dev/null; then
    echo "📝 เพิ่ม tmp_empire_sync เข้าไปใน .gitignore..."
    echo "" >> .gitignore
    echo "# Temporary sync directory" >> .gitignore
    echo "tmp_empire_sync/" >> .gitignore
    echo "✅ อัปเดต .gitignore เรียบร้อยแล้ว"
fi

# 3. ตรวจสอบและแสดงรายชื่อไฟล์ main.go ที่เป็น Entrypoint จริงภายใต้ cmd/
echo ""
echo "📌 รายการ Go Entrypoints หลักในระบบ (cmd/):"
find cmd/ -name "main.go"

echo ""
echo "✨ เสร็จสิ้นกระบวนการทำความสะอาดระบบ!"
