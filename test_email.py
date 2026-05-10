import os
import smtplib
from email.mime.text import MIMEText
from dotenv import load_dotenv

# 加载后端配置
load_dotenv('/Users/coding/Projects/GuyHub/src/backend/.env')

# 读取SMTP配置
smtp_host = os.getenv('SMTP_HOST')
smtp_port = int(os.getenv('SMTP_PORT'))
smtp_user = os.getenv('SMTP_USER')
smtp_password = os.getenv('SMTP_PASSWORD')
smtp_from = os.getenv('SMTP_FROM')

# 配置邮件
to_email = 'clouderow@gmail.com'
subject = 'GuyHub邮件服务测试'
content = 'guyhub email serve'

msg = MIMEText(content, 'plain', 'utf-8')
msg['From'] = smtp_from
msg['To'] = to_email
msg['Subject'] = subject

try:
    # 连接SMTP服务器
    server = smtplib.SMTP(smtp_host, smtp_port)
    server.starttls()
    server.login(smtp_user, smtp_password)
    server.sendmail(smtp_user, to_email, msg.as_string())
    server.quit()
    print("✅ 测试邮件发送成功，请查收clouderow@gmail.com邮箱（含垃圾邮件目录）")
except Exception as e:
    print(f"❌ 邮件发送失败，错误信息：{str(e)}")
