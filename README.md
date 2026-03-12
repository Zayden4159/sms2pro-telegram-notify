# SMS2PRO Monitro

ระบบตรวจสอบ credit และ sender status ของ SMS2PRO
แจ้งเตือนผ่าน Telegram อันโนมัติ วันละ 2 รอบ (10:00, 18:00)

## Tach
- Go
- SMS2PRO API
- Telegram Bot API

## Setup
1. cp .env.example .env
2. แก้ค่าใน .env
3. go run main.go