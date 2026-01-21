package llm

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// 使用本地 httptest.Server 模拟百炼服务，验证：
//   - Authorization 头是否正确携带 Bearer token
//   - 请求体是否为合法 JSON，且包含 input.prompt 字段及 transcript 内容
//   - 函数能正确提取 output.text 作为返回值
func TestCallBailian_BuildsCorrectRequestAndReturnsBody(t *testing.T) {
	const fakeAPIKey = "test-api-key"
	const innerText = `{"summary":"ok"}`

	var capturedAuth string
	var capturedPath string
	var capturedBody map[string]any

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedAuth = r.Header.Get("Authorization")
		capturedPath = r.URL.Path

		defer r.Body.Close()
		if err := json.NewDecoder(r.Body).Decode(&capturedBody); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		respBody := `{"output":{"finish_reason":"stop","text":` + strconv.Quote(innerText) + `}}`
		_, _ = w.Write([]byte(respBody))
	}))
	defer server.Close()

	// 配置环境变量，让 CallBailian 指向本地测试服务。
	t.Setenv("DASHSCOPE_API_KEY", fakeAPIKey)
	t.Setenv("DASHSCOPE_BASE_URL", server.URL)

	const transcript = "This is a sample transcript."
	out, err := CallBailian(transcript)
	if err != nil {
		t.Fatalf("CallBailian returned error: %v", err)
	}

	if out != innerText {
		t.Fatalf("unexpected response body, got %q, want %q", out, innerText)
	}

	// 校验 Authorization 头
	if capturedAuth != "Bearer "+fakeAPIKey {
		t.Errorf("unexpected Authorization header, got %q, want %q", capturedAuth, "Bearer "+fakeAPIKey)
	}

	// 校验 URL 路径（此处只做前缀校验，避免与具体 appID 强耦合）
	if !strings.HasPrefix(capturedPath, "/api/v1/apps/") || !strings.HasSuffix(capturedPath, "/completion") {
		t.Errorf("unexpected request path, got %q", capturedPath)
	}

	// 校验请求体结构及内容
	input, ok := capturedBody["input"].(map[string]any)
	if !ok {
		t.Fatalf("request body missing 'input' object: %#v", capturedBody)
	}
	prompt, ok := input["prompt"].(string)
	if !ok {
		t.Fatalf("'input.prompt' is not a string: %#v", input["prompt"])
	}
	if !strings.Contains(prompt, transcript) {
		t.Errorf("prompt does not contain transcript; prompt=%q transcript=%q", prompt, transcript)
	}

	// 确认 output.text 的内容被正确返回
	if out != innerText {
		t.Fatalf("unexpected response body, got %q, want %q", out, innerText)
	}
}

// TestLoadPromptTemplateFromFile 确认 prompt 可以从配置文件正确加载。
func TestLoadPromptTemplateFromFile(t *testing.T) {
	// 重置缓存状态，确保本测试可以重新加载配置文件。
	promptOnce = sync.Once{}
	promptLoadErr = nil
	cachedPrompt = ""

	// 创建一个临时目录和文件，模拟外部配置。
	dir := t.TempDir()
	p := filepath.Join(dir, "prompt.txt")

	const content = "hello prompt %s"
	if err := os.WriteFile(p, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write temp prompt file: %v", err)
	}

	// 指向我们的临时文件。
	if err := os.Setenv("BAILIAN_PROMPT_FILE", p); err != nil {
		t.Fatalf("failed to set env: %v", err)
	}

	// 直接调用内部加载函数，预期返回内容即为我们写入的模板。
	got, err := loadPromptTemplate()
	if err != nil {
		t.Fatalf("loadPromptTemplate returned error: %v", err)
	}
	if got != content {
		t.Fatalf("unexpected prompt content, got %q, want %q", got, content)
	}
}

