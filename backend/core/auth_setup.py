# Project Name: ThitNueaHub-Core-Master
# Folder Path: /backend/core/
# File Name: auth_setup.py

import os
from google_auth_oauthlib.flow import InstalledAppFlow

# กำหนดสิทธิ์การเข้าถึง (Scopes) ที่ต้องการ
SCOPES = ['https://www.googleapis.com/auth/drive.readonly']

def main():
    # ตรวจสอบว่ามีไฟล์ client_secret.json ที่ดาวน์โหลดมาจาก Google Cloud หรือยัง
    client_secret_path = 'client_secret.json'
    
    if not os.path.exists(client_secret_path):
        print("❌ ไม่พบไฟล์ client_secret.json กรุณานำไฟล์มาวางไว้ในโฟลเดอร์นี้ก่อน")
        return

    # สร้าง Flow จาก Client Secret
    flow = InstalledAppFlow.from_client_secrets_file(
        client_secret_path, SCOPES)
    
    # รันเซิร์ฟเวอร์ชั่วคราวเพื่อรับ Token (รองรับการรันบน Termux แบบ Localhost)
    cred = flow.run_local_server(port=8080, prompt='consent')

    # บันทึก Token ลงไฟล์ token.json สำหรับใช้งานกับแอปพลิเคชันต่อไป
    with open('token.json', 'w') as token:
        token.write(cred.to_json())
    
    print("✅ ออก OAuth Token สำเร็จ! บันทึกลง 'token.json' เรียบร้อยแล้ว")

if __name__ == '__main__':
    main()
