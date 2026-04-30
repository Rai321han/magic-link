package services

import (
	"fmt"
	"net/smtp"

	beego "github.com/beego/beego/v2/server/web"
)

type MailService struct{}

func NewMailService() *MailService {
	return &MailService{}
}

func (ms *MailService) SendMagicLink(email string, token string) error {

	// frontend URL from config
	baseURL, err := beego.AppConfig.String("frontendurl")
	if err != nil {
		return err
	}

	from, err := beego.AppConfig.String("email::from")
	if err != nil {
		return err
	}

	username, err := beego.AppConfig.String("email::username")
	if err != nil {
		return err
	}

	password, err := beego.AppConfig.String("email::password")
	if err != nil {
		return err
	}

	host, err := beego.AppConfig.String("email::host")
	if err != nil {
		return err
	}

	port, err := beego.AppConfig.Int("email::emailport")
	if err != nil {
		return err
	}

	link := fmt.Sprintf("%s/auth/verify?token=%s", baseURL, token)

	// 2. Email content
	subject := "Verify Your Email Address"
	body := fmt.Sprintf(`
<!DOCTYPE html>
<html>
  <body style="margin:0;padding:0;background-color:#f4f4f4;font-family:Arial,Helvetica,sans-serif;">
    <div style="max-width:520px;margin:40px auto;background:#ffffff;border-radius:12px;padding:32px;text-align:center;box-shadow:0 8px 20px rgba(0,0,0,0.08);">

      <h2 style="margin:0 0 16px;font-size:22px;color:#222;">
        Verify your email address
      </h2>

      <p style="font-size:14px;color:#555;line-height:1.5;margin-bottom:24px;">
        Use the button below to securely sign in. This link will expire in <b>15 minutes</b>.
      </p>

      <a href="%s"
         style="display:inline-block;padding:12px 20px;background:#111;color:#fff;
                text-decoration:none;border-radius:8px;font-size:14px;font-weight:600;">
        Verify Email
      </a>

      <p style="margin-top:24px;font-size:12px;color:#888;word-break:break-all;">
        If the button doesn’t work, copy and paste this link:
        <br />
        <a href="%s" style="color:#555;">%s</a>
      </p>

      <hr style="margin:24px 0;border:none;border-top:1px solid #eee;" />

      <p style="font-size:11px;color:#aaa;">
        If you didn’t request this email, you can safely ignore it.
      </p>

    </div>
  </body>
</html>
`, link, link, link)

	// 3. Full email message
	message := fmt.Sprintf(
		"From: %s\r\n"+
			"To: %s\r\n"+
			"Subject: %s\r\n"+
			"MIME-Version: 1.0\r\n"+
			"Content-Type: text/html; charset=\"UTF-8\"\r\n\r\n"+
			"%s",
		from, email, subject, body,
	)

	// 4. SMTP auth (Mailtrap)
	auth := smtp.PlainAuth(
		"",
		username,
		password,
		host,
	)

	// 5. Send email
	addr := fmt.Sprintf("%s:%d", host, port)

	return smtp.SendMail(
		addr,
		auth,
		from,
		[]string{email},
		[]byte(message),
	)
}
