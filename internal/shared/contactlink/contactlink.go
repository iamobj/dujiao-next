// Package contactlink 统一主站与分销站客服联系方式链接的校验规则。
package contactlink

import (
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"
)

const weChatMaxRunes = 500

// IsTelegram 判断是否为 Telegram 联系链接。
func IsTelegram(value string) bool {
	return strings.HasPrefix(value, "https://telegram.me/") ||
		strings.HasPrefix(value, "https://t.me/") ||
		strings.HasPrefix(value, "tg://")
}

// IsWhatsApp 判断是否为 WhatsApp 联系链接。
func IsWhatsApp(value string) bool {
	return strings.HasPrefix(value, "https://wa.me/") ||
		strings.HasPrefix(value, "https://api.whatsapp.com/")
}

// IsWeChatImage 判断是否为合法的微信二维码图片地址（https:// 或 /uploads/）。
func IsWeChatImage(value string) bool {
	if value == "" || utf8.RuneCountInString(value) > weChatMaxRunes {
		return false
	}
	for _, r := range value {
		if unicode.IsControl(r) || unicode.IsSpace(r) {
			return false
		}
	}
	if strings.HasPrefix(value, "/uploads/") {
		return !strings.Contains(value, "..")
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Host == "" || parsed.Scheme != "https" {
		return false
	}
	return true
}

// IsWeChat 判断是否为合法的微信联系方式（纯文本微信号，或 https:// / /uploads/ 图片地址）。
func IsWeChat(value string) bool {
	if value == "" || utf8.RuneCountInString(value) > weChatMaxRunes {
		return false
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return false
		}
	}
	if strings.HasPrefix(value, "/") || strings.Contains(value, "://") {
		return IsWeChatImage(value)
	}
	lower := strings.ToLower(value)
	for _, scheme := range []string{"javascript:", "vbscript:", "data:", "file:"} {
		if strings.HasPrefix(lower, scheme) {
			return false
		}
	}
	return true
}
