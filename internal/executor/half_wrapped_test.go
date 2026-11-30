package executor

import (
	"testing"

	"github.com/tidwall/gjson"
)

// 本测试复现 thinking 处理器先写入 request.generationConfig、正文仍在顶层的情况
func TestGeminiCLIRequestBodyMergesHalfWrappedPayload(t *testing.T) {
	payload := []byte(`{"contents":[{"role":"user","parts":[{"text":"hi"}]}],"generationConfig":{"maxOutputTokens":200},"request":{"generationConfig":{"thinkingConfig":{"thinkingBudget":1024,"includeThoughts":true}}}}`)
	body := geminiCLIRequestBody("gemini-2.5-pro", payload)
	if gjson.GetBytes(body, "contents").Exists() {
		t.Fatalf("top-level contents must be moved into request: %s", body)
	}
	if gjson.GetBytes(body, "request.contents.0.parts.0.text").String() != "hi" {
		t.Fatalf("request.contents missing: %s", body)
	}
	if gjson.GetBytes(body, "request.generationConfig.maxOutputTokens").Int() != 200 {
		t.Fatalf("maxOutputTokens lost: %s", body)
	}
	if gjson.GetBytes(body, "request.generationConfig.thinkingConfig.thinkingBudget").Int() != 1024 {
		t.Fatalf("thinkingConfig lost: %s", body)
	}
}
