package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

// CallBailian 调用阿里百炼应用并返回「模型主输出文本」。
//
// 约定（中间协议）：
//   - 返回值是百炼应用响应中的 output.text 字段内容（通常是一个 JSON 字符串），
//     而不是整个 HTTP 响应的外层封包；
//   - 上层（例如 analysis 包）可以直接对该字符串做 json.Unmarshal。
func CallBailian(transcript string) (string, error) {
	apiKey := os.Getenv("DASHSCOPE_API_KEY")
	if apiKey == "" {
		return "", fmt.Errorf("环境变量 DASHSCOPE_API_KEY 未设置")
	}

	baseURL := os.Getenv("DASHSCOPE_BASE_URL")
	if baseURL == "" {
		baseURL = "https://dashscope.aliyuncs.com"
	}

	// 由于 prompt 已在本地完全定义，这里固定使用一个应用 ID 调用，
	// 不再依赖环境变量动态切换应用。
	const appID = "0c01adb91f084163867c65bc40a7e547"

	url := fmt.Sprintf("%s/api/v1/apps/%s/completion", baseURL, appID)
	log.Printf("[llm] 调用百炼应用，url=%s transcriptLen=%d", url, len(transcript))

	// 请求体：将整段 transcript 作为 prompt 发送给“内容理解”应用。
	// 使用 json.Marshal 保证所有换行、引号都被正确转义，避免出现「Required body invalid」错误。
	promptTemplate, err := loadPromptTemplate()
	if err != nil {
		// 读取配置失败时，仅打印日志，继续使用内置默认模板，保证功能可用。
		log.Printf("[llm] 读取百炼 prompt 配置失败，使用内置默认模板: %v", err)
		promptTemplate = defaultPromptTemplate
	}

	reqBody := map[string]any{
		"input": map[string]any{
			"prompt": fmt.Sprintf(promptTemplate, transcript),
		},
		"parameters": map[string]any{},
		"debug":      map[string]any{},
	}

	payload, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("序列化请求体失败: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(payload))
	if err != nil {
		return "", fmt.Errorf("创建 HTTP 请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", apiKey))

	client := &http.Client{
		Timeout: 3 * time.Minute,
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("调用百炼应用失败: %w", err)
	}
	defer resp.Body.Close()

	log.Printf("[llm] 百炼响应: status=%s", resp.Status)

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("读取百炼响应失败: %w", err)
	}

	// 百炼应用的响应外层通常包含 output.text，这里做一层适配：
	// - 如果能成功解析并拿到非空的 output.text，就返回该字段；
	// - 否则退回到返回整个响应字符串，保证兼容性。
	type appOutput struct {
		Text string `json:"text"`
	}
	type appResponse struct {
		Output appOutput `json:"output"`
	}

	var ar appResponse
	if err := json.Unmarshal(respBytes, &ar); err == nil && ar.Output.Text != "" {
		return ar.Output.Text, nil
	}

	// 解析失败或没有 text 字段时，退回完整响应体。
	return string(respBytes), nil
}

var (
	promptOnce            sync.Once
	cachedPrompt          string
	promptLoadErr         error
	defaultPromptTemplate = `你是一位资深的结构化面试教练。现在我会给你一段面试的文字稿（transcript），
请你只做如下事情：

1. 阅读并理解整段面试内容；
2. 用中文给出结构化的分析结果，并且**只返回一个 JSON 对象**，不要有任何多余说明、自然语言、前后缀。

JSON 的字段要求如下（全部为小写下划线命名）：
- "summary": string，整场面试的简短概述总结（1-3 句话）；
- "highlights": array，高光表现列表，每项是一个对象：
    - "summary": string，此高光点的一句话总结；
    - "evidence": string，可选，来自原文的关键佐证语句；
- "lowlights": array，风险点 / 表现欠佳列表，每项是一个对象：
    - "summary": string，此风险点的一句话总结；
    - "risk_level": string，可选，枚举 "low" | "medium" | "high"；
    - "evidence": string，可选，来自原文的关键佐证语句；
- "key_entities": array，和面试主题相关的关键信息（人名、公司、岗位、项目、技术等），每项是一个对象：
    - "type": string，枚举 "person" | "organization" | "role" | "project" | "technology" | "other"；
    - "name": string，实体名称；
    - "context": string，可选，简单说明该实体在本次面试中的意义。

请严格保证返回内容是**合法的 JSON**，字段名和上面完全一致，不要返回注释，不要多返回额外字段。

下面是一个示例（few-shot），仅供你学习输出格式和风格：

示例 transcript：
"Interviewer: Can you briefly introduce your background?
Candidate: I have 5 years of experience in backend development, mainly using Go and Kubernetes on Alibaba Cloud. 
Previously I worked at Example Corp as a senior engineer, leading a small team to build a high-availability payment system."

示例期望输出：
{
  "summary": "候选人有 5 年 Go 后端经验，熟悉 Kubernetes 和阿里云，并有带团队搭建高可用支付系统的经历。",
  "highlights": [
    {
      "summary": "有 5 年后端开发经验，主攻 Go 和 Kubernetes。",
      "evidence": "I have 5 years of experience in backend development, mainly using Go and Kubernetes on Alibaba Cloud."
    },
    {
      "summary": "曾在 Example Corp 担任高级工程师并带领小团队。",
      "evidence": "Previously I worked at Example Corp as a senior engineer, leading a small team..."
    }
  ],
  "lowlights": [],
  "key_entities": [
    {
      "type": "organization",
      "name": "Example Corp",
      "context": "候选人曾在此担任高级工程师并带领团队。"
    },
    {
      "type": "technology",
      "name": "Go",
      "context": "候选人主要使用的后台开发语言。"
    },
    {
      "type": "technology",
      "name": "Kubernetes",
      "context": "候选人熟悉的云原生基础设施。"
    }
  ]
}

现在请分析下面这段真实的面试文字稿，并按照完全相同的 JSON 结构与字段名输出结果：

%s`
)

// loadPromptTemplate 从配置文件中读取百炼应用的 prompt 模板，并做一次缓存。
// 配置路径优先读取环境变量 BAILIAN_PROMPT_FILE，默认为 "./config/bailian_prompt.txt"。
// 模板中可以使用一个 "%s" 占位符，用于插入最终的 transcript。
func loadPromptTemplate() (string, error) {
	promptOnce.Do(func() {
		path := os.Getenv("BAILIAN_PROMPT_FILE")
		if path == "" {
			path = "config/bailian_prompt.txt"
		}
		data, err := os.ReadFile(path)
		if err != nil {
			promptLoadErr = err
			return
		}
		cachedPrompt = string(data)
	})

	if promptLoadErr != nil {
		return "", promptLoadErr
	}
	if cachedPrompt == "" {
		return defaultPromptTemplate, nil
	}
	return cachedPrompt, nil
}
