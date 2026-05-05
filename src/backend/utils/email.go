package utils

import (
	"fmt"
	"math/rand"
	"strconv"
	"time"

	"gopkg.in/gomail.v2"
)

type EmailConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	FromName string
	FromEmail string
}

var emailConfig EmailConfig

func InitEmail(config EmailConfig) {
	emailConfig = config
}

// GenerateVerifyCode 生成6位数字验证码
func GenerateVerifyCode() string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	code := r.Intn(900000) + 100000
	return strconv.Itoa(code)
}

// SendVerifyCode 发送邮箱验证码
func SendVerifyCode(toEmail string, code string) error {
	m := gomail.NewMessage()
	m.SetHeader("From", m.FormatAddress(emailConfig.FromEmail, emailConfig.FromName))
	m.SetHeader("To", toEmail)
	m.SetHeader("Subject", "GuyHub 邮箱验证码")
	
	body := fmt.Sprintf(`
	<div style="max-width: 600px; margin: 0 auto; padding: 20px; font-family: Arial, sans-serif;">
		<h2>欢迎使用 GuyHub</h2>
		<p>您的验证码是：<strong style="font-size: 24px; color: #2563eb;">%s</strong></p>
		<p>验证码有效期为 %d 分钟，请勿泄露给他人。</p>
		<p>如果不是您本人操作，请忽略此邮件。</p>
		<hr>
		<p>此邮件由系统自动发送，请勿回复。</p>
	</div>
	`, code, 5)
	
	m.SetBody("text/html", body)
	
	d := gomail.NewDialer(emailConfig.Host, emailConfig.Port, emailConfig.Username, emailConfig.Password)
	
	if err := d.DialAndSend(m); err != nil {
		return err
	}
	
	return nil
}
