package service

import (
	"fmt"
	"html"

	"github.com/QuantumNous/new-api/common"
)

// VerificationEmail renders a code email for registration or an email change.
func VerificationEmail(code string, minutes int, intro, securityAdvice string) (string, string) {
	subject := fmt.Sprintf("%s | Your verification code", common.SystemName)
	content := fmt.Sprintf(`<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Verification code</title></head>
<body style="margin:0;padding:0;background-color:#f3f5f9;font-family:Arial,Helvetica,sans-serif;color:#172033;">
<table role="presentation" width="100%%" cellspacing="0" cellpadding="0" style="background-color:#f3f5f9;"><tr><td align="center" style="padding:40px 16px;">
<table role="presentation" width="100%%" cellspacing="0" cellpadding="0" style="max-width:520px;background-color:#ffffff;border:1px solid #e3e8f0;border-radius:12px;">
<tr><td style="padding:32px 32px 12px;font-size:14px;font-weight:bold;letter-spacing:0.04em;color:#4f46e5;">%s</td></tr>
<tr><td style="padding:0 32px 24px;"><h1 style="margin:0 0 16px;font-size:26px;line-height:1.25;color:#172033;">Your verification code</h1>
<p style="margin:0 0 24px;font-size:15px;line-height:1.6;color:#475569;">%s</p>
<table role="presentation" width="100%%" cellspacing="0" cellpadding="0"><tr><td align="center" style="padding:20px;background-color:#f4f5ff;border:1px solid #e0e2ff;border-radius:8px;font-size:32px;font-weight:bold;letter-spacing:8px;color:#3730a3;"><strong>%s</strong></td></tr></table>
<p style="margin:20px 0 0;font-size:14px;line-height:1.6;color:#475569;">This code expires in <strong>%d minutes</strong>. Enter it on the verification screen to continue.</p>
<p style="margin:20px 0 0;font-size:14px;line-height:1.6;color:#475569;">%s</p></td></tr>
<tr><td style="padding:20px 32px;border-top:1px solid #e9edf3;font-size:12px;line-height:1.5;color:#64748b;">This is an automated message from %s.</td></tr>
</table></td></tr></table></body></html>`, html.EscapeString(common.SystemName), html.EscapeString(intro), html.EscapeString(code), minutes, html.EscapeString(securityAdvice), html.EscapeString(common.SystemName))
	return subject, content
}
