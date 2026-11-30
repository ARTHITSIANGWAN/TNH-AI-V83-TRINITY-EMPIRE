# Project Name: ThitNueaHub-Core-Master
# Folder Path: /backend/
# File Name: auth_setup.py

import os
import json
from google_auth_oauthlib.flow import InstalledAppFlow
from google.oauth2.credentials import Credentials
from google.auth.transport.requests import Request

# ขอบเขตสิทธิ์การใช้งาน (OAuth Scopes)
SCOPES = ['https://www.googleapis.com/auth/cloud-platform']

def main():
    client_secret_file = 'client_secret.json'
    token_file = 'token.json'
    
    if not os.path.exists(client_secret_file):
        print("❌ ไม่พบไฟล์ client_secret.json! กรุณานำไฟล์ OAuth Credentials มาวางในโฟลเดอร์นี้ก่อนรันสคริปต์")
        return

    creds = None
    if os.path.exists(token_file):
        creds = Credentials.from_authorized_user_file(token_file, SCOPES)
        
    if not creds or not creds.valid:
        if creds and creds.expired and creds.refresh_token:
            print("🔄 กำลังรีเฟรช OAuth Access Token...")
            creds.refresh(Request())
        else:
            print("🔑 กำลังเริ่มต้นกระบวนการยืนยันตัวตน Google OAuth2...")
            flow = InstalledAppFlow.from_client_secrets_file(client_secret_file, SCOPES)
            creds = flow.run_local_server(port=8080)
            
        with open(token_file, 'w') as token:
            token.write(creds.to_json())
            print("✅ บันทึก credentials ลงใน token.json เรียบร้อยแล้ว!")

if __name__ == '__main__':
    main()
