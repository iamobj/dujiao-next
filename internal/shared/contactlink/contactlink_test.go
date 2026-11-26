package contactlink

import "testing"

func TestIsWeChatAndImage(t *testing.T) {
	validText := []string{
		"my_wechat_123",
		"wxid_abc123-XYZ",
		"微信客服：dujiao",
	}
	for _, v := range validText {
		if !IsWeChat(v) {
			t.Fatalf("expected valid wechat text %q to pass", v)
		}
		if IsWeChatImage(v) {
			t.Fatalf("expected plain text %q not to be treated as image", v)
		}
	}

	validImages := []string{
		"https://cdn.example.com/qr.png",
		"/uploads/reseller/wechat-qr.webp",
	}
	for _, v := range validImages {
		if !IsWeChat(v) || !IsWeChatImage(v) {
			t.Fatalf("expected valid wechat image %q to pass both checks", v)
		}
	}

	invalid := []string{
		"",
		"http://cdn.example.com/qr.png",
		"https://",
		"//cdn.example.com/qr.png",
		"/etc/passwd",
		"/uploads/../secret.png",
		"https://cdn.example.com/qr code.png",
		"javascript:alert(1)",
		"JAVASCRIPT:alert(1)",
		"data:image/png;base64,abc",
		"line1\nline2",
	}
	for _, v := range invalid {
		if IsWeChat(v) {
			t.Fatalf("expected invalid wechat %q to be rejected", v)
		}
	}
}
