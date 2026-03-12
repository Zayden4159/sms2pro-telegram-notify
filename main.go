package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type APIResponse struct {
	CodeSYS string  `json:"codeSYS"`
	Message string  `json:"message"`
	Data    *[]Data `json:"data"`
}
type Data struct {
	CustomerEmail *string   `json:"customer_email"`
	CurrentPlan   *string   `json:"current_plan"`
	ExpiresAt     *string   `json:"expires_at"`
	Credit        *int      `json:"credit"`
	Senders       *[]Sender `json:"senders"`
}
type Sender struct {
	SenderName   *string `json:"sender_name"`
	SenderType   *string `json:"sender_type"`
	SenderStatus *string `json:"sender_status"`
}
type SMS2PRO struct {
	CustomerEmails []string `json:"customer_emails"`
}
type Telegram struct {
	ChatId    string `json:"chat_id"`
	Text      string `json:"text"`
	ParseMode string `json:"parse_mode"`
}

func str(p *string) string {
	if p == nil {
		return "null"
	}
	return *p
}

func formatDate(d *string) string {
	var expiryStr string
	if d != nil {
		t, err := time.Parse(time.RFC3339Nano, *d)
		if err != nil {
			expiryStr = "รูปแบบวันที่ผิด"
		} else {
			expiryStr = t.Format(time.DateTime)
		}
	} else {
		expiryStr = "ไม่มี"
	}
	return expiryStr
}

func formatPlan(p *string) string {
	if p == nil {
		return "ไม่มี"
	}
	return *p
}

func filterSendersByType(senders *[]Sender, sType string) []Sender {
	var filtered []Sender

	if senders == nil {
		return filtered
	}

	for _, s := range *senders {
		if s.SenderType != nil && *s.SenderType == sType {
			filtered = append(filtered, s)
		} else {
			continue
		}
	}

	return filtered
}

func formatCustomerReport(d Data, targetSenders []Sender) string {
	var b strings.Builder

	fmt.Fprintf(&b, "อีเมล: %s\n", str(d.CustomerEmail))
	fmt.Fprintf(&b, "เครดิตคงเหลือ: %d\n", *d.Credit)
	fmt.Fprintf(&b, "แพ็คเกจปัจจุบัน: %s\n", formatPlan(d.CurrentPlan))
	fmt.Fprintf(&b, "หมดอายุใน: %s\n\n", formatDate(d.ExpiresAt))

	for i, s := range targetSenders {
		fmt.Fprintf(&b, "Sender Name: %s\n", str(s.SenderName))
		fmt.Fprintf(&b, "Sender Status: %s\n", str(s.SenderStatus))
		if i != len(targetSenders)-1 {
			fmt.Fprintf(&b, "Sender Type: %s\n\n", str(s.SenderType))
		} else {
			fmt.Fprintf(&b, "Sender Type: %s\n", str(s.SenderType))
		}
	}

	return b.String()
}

func sender(data *[]Data, sType string) {
	var builder strings.Builder

	for index, d := range *data {

		Senders := filterSendersByType(d.Senders, sType)

		if len(Senders) == 0 {
			continue
		}

		builder.WriteString(formatCustomerReport(d, Senders))

		if index != len(*data)-1 {
			builder.WriteString("_______________________\n\n")
		}
	}

	chatId := os.Getenv("CHAT_ID_SMS")
	sendTelegram(chatId, builder.String(), "HTML")
}

func sendTelegram(chatId string, text string, parseMode string) error {
	token := os.Getenv("TOKEN_TELEGRAM")
	url := fmt.Sprintf("https://api.telegram.org/%s/sendMessage", token)

	payload := Telegram{
		ChatId:    chatId,
		Text:      text,
		ParseMode: parseMode,
	}
	jsonData, err := json.Marshal(payload)

	if err != nil {
		return fmt.Errorf("error marshaling JSON: %v", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")

	client := http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("error sending request: %v", err)
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("error reading response: %v", err)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("telegram API error: %s - %s", resp.Status, string(body))
	}

	log.Printf("Telegram response: %s", string(body))
	return nil
}

func fetchSMS() {
	emalis := strings.Split(os.Getenv("CUSTOMER_EMAILS"), ",")

	payload := SMS2PRO{
		CustomerEmails: emalis,
	}

	url := os.Getenv("API_URL_SMS")
	jsonData, _ := json.Marshal(payload)

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		log.Fatalf("Error creating request: %v", err)
	}

	authSMS := os.Getenv("TOKEN_SMS2PRO")

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", authSMS))

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("Error sending request: %v", err)
	}

	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	var result APIResponse

	err = json.Unmarshal(body, &result)
	if err != nil {
		log.Fatal(err)
	}

	sender(result.Data, "otp")
	sender(result.Data, "mkt")
}

func main() {
	err := godotenv.Load()

	if err != nil {
		log.Fatal("Error loading .env file")
	}
	loc, _ := time.LoadLocation("Asia/Bangkok")

	for {

		now := time.Now().In(loc)

		targetTimes := []time.Time{
			time.Date(now.Year(), now.Month(), now.Day(), 10, 0, 0, 0, loc),
			time.Date(now.Year(), now.Month(), now.Day(), 18, 0, 0, 0, loc),
		}
		var nextTarget time.Time
		found := false

		for _, target := range targetTimes {
			if target.After(now) {
				nextTarget = target
				found = true
				break
			}
		}

		if !found {
			tomorrow := now.Add(24 * time.Hour)
			nextTarget = time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), 10, 0, 0, 0, loc)
		}

		sleep := time.Until(nextTarget)
		log.Printf("จะส่งเวลา: %s (อีก %v)", nextTarget.Format("2006-01-02 15:04:05"), sleep)

		time.Sleep(sleep)

		log.Println("กำลังส่งข้อความ...")
		fetchSMS()
		log.Println("ส่งข้อความเรียบร้อย")

	}
}
