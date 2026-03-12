# sms2pro-monitor

ระบบตรวจสอบเครดิตและสถานะ Sender ของ SMS2PRO และแจ้งเตือนอัตโนมัติผ่าน Telegram

## Features

- ดึงข้อมูลเครดิตคงเหลือ, แพ็คเกจ และวันหมดอายุของแต่ละ account
- ตรวจสอบสถานะ Sender แยกตาม type (OTP / Marketing)
- แจ้งเตือนผ่าน Telegram Bot อัตโนมัติ วันละ 2 รอบ (10:00, 18:00)
- รองรับหลาย account พร้อมกัน

## Tech Stack

- **Go** — ภาษาหลัก
- **SMS2PRO API** — ดึงข้อมูล credit และ sender
- **Telegram Bot API** — ส่งการแจ้งเตือน
- **godotenv** — จัดการ environment variables

## Setup

### 1. Clone repo

```bash
git clone https://github.com/yourusername/sms2pro-monitor.git
cd sms2pro-monitor
```

### 2. ติดตั้ง dependencies

```bash
go mod tidy
```

### 3. ตั้งค่า environment

```bash
cp .env.example .env
```

แก้ค่าใน `.env`

```env
TOKEN_TELEGRAM=bot123456:ABC-xxx
TOKEN_SMS2PRO=your_sms2pro_token
API_URL_SMS=https://your-sms2pro-api-url
CHAT_ID_SMS=-1234567890
CUSTOMER_EMAILS=email1@example.com,email2@example.com
```

### 4. รัน

```bash
go run .
```

## ตัวอย่างการแจ้งเตือน

```
อีเมล: example@gmail.com
เครดิตคงเหลือ: 1500
แพ็คเกจปัจจุบัน: PRO
หมดอายุใน: 2025-12-31 00:00:00

Sender Name: MYSHOP
Sender Status: Active
Sender Type: otp
_______________________
```

## Environment Variables

| ตัวแปร | คำอธิบาย |
|---|---|
| `TOKEN_TELEGRAM` | Telegram Bot token |
| `TOKEN_SMS2PRO` | SMS2PRO API token |
| `API_URL_SMS` | SMS2PRO API endpoint |
| `CHAT_ID_SMS` | Telegram chat/group ID |
| `CUSTOMER_EMAILS` | รายการ email คั่นด้วย `,` |

## License

MIT
