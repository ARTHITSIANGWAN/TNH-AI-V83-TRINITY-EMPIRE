// PROJECT NAME: TNH-AI-V83-TRINITY-EMPIRE
// FOLDER PATH: /docs/reports/
// FILE NAME: tnh_media_pipeline_summary_20261113.md

# สรุปการทดสอบระบบและสถาปัตยกรรม Media Pipeline (13 พฤศจิกายน 2026)

**License:** MIT License © 2026 ThitNueaHub (Arthit Siangwan)  
**ORCID:** [0009-0000-2893-3361](https://orcid.org/0009-0000-2893-3361)  
**System Standard:** `tnh_ai` | `lowercase_minimal_style` | `mobile first 100%`

---

## 1. ผลการรันทดสอบระบบและการแก้ปัญหาหน้างาน (Execution & Troubleshooting Log)

* **แก้ไข Go Module และ Compilation Error:** ติดตั้ง `go.mod` (`go mod init` / `go get github.com/gofiber/fiber/v2`) และเปลี่ยนคำสั่งปิดระบบจาก `log.Fatal` เป็น `log.Error` ตามมาตรฐาน `log/slog` ของ Go ทำให้คอมไพล์และรันบน Termux ได้สมบูรณ์
* **แยกโครงสร้างหน้าบ้าน-หลังบ้าน (Strict Layer Separation):** แยกไฟล์ UI (`public/index.html`) ออกจากตัวควบคุมหลัก (`main.go`) และผูกพอร์ตภายในไว้ที่ `127.0.0.1:2026` ป้องกันแกนระบบรั่วไหลออกสาธารณะและทำงานแบบ Local-First ได้แม้ไม่เปิด Cloudflare Tunnel
* **อุดช่องโหว่ Error 404 และล็อก Case Sensitivity:** จัดระเบียบ Struct ภาษา Go ให้ใช้ตัวพิมพ์ใหญ่ (Exported Fields) คู่กับ `json:"..."` ตัวพิมพ์เล็กแบบ 100% พร้อมเปิดรับเส้นทาง `POST /api/v1/l6/track` และ `/api/v1/16/track` แก้ปัญหา Log สีแดง `404` รัวๆ ใน Termux
* **แยกท่อเผยแพร่คอนเทนต์ (Channel Isolation):** แยกเส้นทางควบคุมระหว่างช่อง **Sovereign Music** (`clean_songs`) และช่อง **Tech & Coding** ออกจากกัน เพื่อป้องกัน Keyword และ Algorithm ของ YouTube สับสน
* **ผูกตัวตนสาธารณะ (Public Identity & ORCID):** กำหนดตัวตนภายนอกใน `context.ml` และ `README.md` เป็น **Arthit Siangwan** (`arthitsiangwan.dev`) เชื่อมโยงผลงานซอฟต์แวร์เข้ากับ ORCID ID `0009-0000-2893-3361` และเก็บโค้ดลับ V83 Core ไว้ใน Private Repository

---

## 2. มาตรฐานสถานะการผลิตสื่อ (`tnh-media-pipeline-architect`)

ระบบควบคุมการผลิตสื่ออัตโนมัติทำงานบน Pure Go (`127.0.0.1:2026`) ร่วมกับฐานข้อมูล `SQLite WAL` โดยบังคับลำดับสถานะ (State Machine) อย่างเคร่งครัดเพื่อประหยัดทรัพยากรบนมือถือและป้องกันการติดเคลมลิขสิทธิ์:

| ลำดับสถานะ (State) | เงื่อนไขและการทำงานหลัก (Action & Gatekeeper) | ชั้นงานที่รับผิดชอบ |
| :--- | :--- | :--- |
| **1. `DRAFT_IMAGE`** | ตรวจจับไฟล์ภาพ (`.png`) คู่กับไฟล์คีย์เวิร์ด (`.md`) ตรวจสอบ Google Fonts และลายน้ำ `tnh'ai` | L2 (Scribe) / L5 (Auditor) |
| **2. `PAIRED`** | ตรวจสอบไฟล์เสียงต้นฉบับ (`.wav`) ให้ครบทั้ง 3 ชิ้นและจับคู่กับไฟล์ภาพให้สมบูรณ์ | L1–L5 (Local Validation) |
| **3. `PROBATION_7D`** | ใช้ FFmpeg เรนเดอร์วิดีโอทดสอบความละเอียดต่ำ (`144p`) ยิงขึ้น YouTube แบบ `Private` เพื่อทดสอบระบบตรวจจับลิขสิทธิ์ (Content ID) เป็นเวลา 7 วัน | L6 (Adapter) / L7 (Gateway) |
| **4. `CLEARED` / `REJECTED`** | **CLEARED:** ผ่าน 7 วันโดยไม่ติดเคลม ปลดล็อกเข้าสู่ขั้นเรนเดอร์ตัวเต็ม<br>**REJECTED:** หากติดเคลมทำนอง/เสียงซ้ำ ให้หยุดท่อทันที บันทึกสาเหตุลง SQLite WAL และแจ้ง L2/L11 แก้ไข | L5 (Auditor) / L10 (Verifier) |
| **5. `RENDERED`** | สั่ง FFmpeg เรนเดอร์วิดีโอตัวเต็ม `16:9` และคลิปสั้นตัดฮุค `9:16` ด้วยพรีเซ็ตที่ปลอดภัยต่อฮาร์ดแวร์มือถือ | L7 (Pure Go FFmpeg Runner) |
| **6. `SCHEDULED`** | ยิงไฟล์ขึ้น YouTube API สถานะ `Private` พร้อมกำหนดเวลาเผยแพร่ (`publishAt`) โดยแยกท่อช่องเพลงและช่องโค้ดเด็ดขาด | L6 (YouTube Adapter) / L9 (HMAC) |
| **7. `PUBLISHED`** | ตรวจสอบการเปลี่ยนสถานะเป็นสาธารณะตามเวลา `publishAt` (DoD Check) และบันทึกผลลัพธ์จริงลง SQLite WAL | L10 (Decision Verifier) |

---

## 3. กฎเหล็กและการปฏิบัติงานต่อ (Operational Rules)

* **ห้ามข้ามด่าน `PROBATION_7D`:** ห้ามสั่งเรนเดอร์วิดีโอความละเอียดสูง `16:9` และ `9:16` ก่อนผ่านการทดสอบ 144p ครบ 7 วัน เพื่อป้องกันการสูญเสีย CPU และแบตเตอรี่บน Termux
* **หัวกระดาษ 3 บรรทัด:** โค้ด Go และสคริปต์ทุกไฟล์ที่สร้างจาก L7 ต้องระบุ `Project Name`, `Folder Path`, และ `File Name` ไว้บนสุดเสมอ
* **Zero-Garbage Persistence:** บันทึกเฉพาะข้อมูลที่ผ่านการตรวจสอบความถูกต้องแล้วลงใน `SQLite WAL` (`PRAGMA journal_mode=WAL;`) เพื่อใช้เป็นแหล่งความจริงหนึ่งเดียว (SSOT) ของระบบ
