#!/bin/bash
echo "🚀 [TNH Scan Engine]: Triggering sood-soi.yml & security.yml..."
git add .
git commit -m "ci(security): restore dependabot.yml & trigger security scan [sood-soi]"
git push origin main
echo "🔥 [TNH Scan Engine]: Push เรียบร้อย! ตรวจสอบสถานะการสแกนบน GitHub Actions ได้เลยค่ะ!"
