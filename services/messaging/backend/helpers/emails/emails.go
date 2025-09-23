package emails

import "fmt"

func emailTemplate(text, html string) string {
	boundary := "boundary-42"

	// Construct the message
	message := "MIME-Version: 1.0\r\n"
	message += "Content-Type: multipart/alternative; boundary=" + boundary + "\r\n"
	message += "\r\n" // End of headers

	// Plain-text part
	message += "--" + boundary + "\r\n"
	message += "Content-Type: text/plain; charset=\"UTF-8\"\r\n"
	message += "Content-Transfer-Encoding: 7bit\r\n"
	message += "\r\n"
	message += text
	message += "\r\n"

	// HTML part
	message += "--" + boundary + "\r\n"
	message += "Content-Type: text/html; charset=\"UTF-8\"\r\n"
	message += "Content-Transfer-Encoding: 7bit\r\n"
	message += "\r\n"
	message += html
	message += "\r\n"

	// End of message
	message += "--" + boundary + "--\r\n"
	return message
}

func PasswordResetEmail(token string) string {
	link := "http://localhost:3000/auth/reset-password?token=" + token
	text := fmt.Sprintf(`
	Hi there,

	We received a request to reset your password for your YourApp account.

	Click the link below to reset it:

	%s

	If you did not request this, you can safely ignore this email.

	Thanks,  
	The YourApp Team
	`, link)

	html := fmt.Sprintf(`
	<html>
	  <body style="margin: 0; padding: 0; font-family: Arial, sans-serif; background-color: #f6f6f6;">
	    <table width="100%%" bgcolor="#f6f6f6" cellpadding="0" cellspacing="0">
	      <tr>
	        <td>
	          <table align="center" width="600" cellpadding="0" cellspacing="0" bgcolor="#ffffff" style="margin: 40px auto; padding: 40px; border-radius: 8px; box-shadow: 0 2px 8px rgba(0,0,0,0.05);">
	            <tr>
	              <td align="center" style="padding-bottom: 30px;">
	                <h1 style="color: #333333; font-size: 24px; margin: 0;">Reset Your Password</h1>
	              </td>
	            </tr>
	            <tr>
	              <td style="color: #555555; font-size: 16px; line-height: 1.6;">
	                <p>Hi there,</p>
	                <p>We received a request to reset your password for your <strong>YourApp</strong> account.</p>
	                <p>If you made this request, click the button below to reset your password:</p>
	              </td>
	            </tr>
	            <tr>
	              <td align="center" style="padding: 20px 0;">
	                <a href="%s"
		style="word-break: break-all; background-color: #007BFF; color: #ffffff; text-decoration: none; padding: 12px 24px; font-size: 16px; border-radius: 6px; display: inline-block;">
	                  Reset Password
	                </a>
	              </td>
	            </tr>
	            <tr>
	              <td style="color: #555555; font-size: 16px; line-height: 1.6;">
	                <p>If the button above doesn't work, copy and paste this URL into your browser:</p>
		<p><a href="%s" style="word-break: break-all;color: #007BFF;">%s</a></p>
	                <p>If you didn’t request a password reset, you can safely ignore this email.</p>
	              </td>
	            </tr>
	            <tr>
	              <td style="padding-top: 30px; color: #999999; font-size: 14px; text-align: center;">
	                <p>Thanks,<br>The YourApp Team</p>
	              </td>
	            </tr>
	          </table>
	        </td>
	      </tr>
	    </table>
	  </body>
	</html>
	`, link, link, link)
	email := emailTemplate(text, html)
	return email
}

func VerificationCodeEMail(verificationCode string) string {
	text := fmt.Sprintf(`
Hi there,

Thanks for signing up! To complete your registration, please verify your email address using the code below:

Verification Code: %s

If you didn't request this, you can safely ignore this email.

Thanks,  
The Team
`, verificationCode)

	html := fmt.Sprintf(`
<!DOCTYPE html>
<html lang="en">
  <head>
    <meta charset="UTF-8" />
    <title>Verify Your Email Address</title>
    <style>
      body {
        font-family: Arial, sans-serif;
        color: #333;
        padding: 20px;
        background-color: #f9f9f9;
      }
      .container {
        max-width: 500px;
        margin: auto;
        background: white;
        padding: 20px;
        border-radius: 8px;
        border: 1px solid #ddd;
      }
      .code {
        font-size: 24px;
        font-weight: bold;
        background: #f0f0f0;
        padding: 10px;
        text-align: center;
        letter-spacing: 4px;
        border-radius: 4px;
        margin: 20px 0;
      }
      .footer {
        font-size: 12px;
        color: #777;
        margin-top: 30px;
      }
    </style>
  </head>
  <body>
    <div class="container">
      <h2>Verify Your Email Address</h2>
      <p>Hi there,</p>
      <p>Thanks for signing up! To complete your registration, please verify your email address by entering the code below:</p>
      <div class="code">%s</div>
      <p>If you didn’t request this, you can safely ignore this email.</p>
      <div class="footer">Thanks,<br />The Team</div>
    </div>
  </body>
</html>
`, verificationCode)
	email := emailTemplate(text, html)
	return email
}
