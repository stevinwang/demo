package analysis

import (
	"encoding/json"
	"log"
	"regexp"
	"strings"

	"github.com/example/interview-summary-backend/internal/llm"
)

// 抽象出一个可替换的调用函数，便于在单元测试中注入 mock，
// 避免真实调用外部百炼服务。
var callBailianFunc = llm.CallBailian

// Result 定义 /api/analyze 的返回结构。
type Result struct {
	Highlights []Highlight `json:"highlights"`
	Lowlights  []Lowlight  `json:"lowlights"`
	Entities   []Entity    `json:"entities"`
}

type Highlight struct {
	Summary  string `json:"summary"`
	Evidence string `json:"evidence,omitempty"`
}

type Lowlight struct {
	Summary   string `json:"summary"`
	RiskLevel string `json:"risk_level,omitempty"`
	Evidence  string `json:"evidence,omitempty"`
}

type Entity struct {
	Type    string `json:"type"`
	Name    string `json:"name"`
	Context string `json:"context,omitempty"`
}

// AnalyzeTranscript 是 interview transcript 分析的统一入口。
// - 当前实现为简单规则引擎，保证可预测、可测试；
// - 未来接入 Ali 千问等大模型时，可以在不改变 Result 结构的前提下，
//   在这里增加一个「模型分析 → 结果融合」的流程。
func AnalyzeTranscript(transcript string) Result {
	trimmed := strings.TrimSpace(transcript)
	if trimmed == "" {
		return Result{
			Highlights: []Highlight{},
			Lowlights:  []Lowlight{},
			Entities:   []Entity{},
		}
	}

	// 优先尝试调用百炼应用进行分析；如果失败或响应无法解析为预期结构，
	// 则回退到本地规则分析，保证接口行为稳定。
	raw, err := callBailianFunc(trimmed)
	if err != nil {
		log.Printf("[analysis] 调用百炼应用失败，fallback 到规则分析: %v", err)
		return ruleBasedAnalyze(trimmed)
	}

	// 预期百炼返回的 JSON 结构（与 prompt 中定义保持一致）。
	type bailianHighlight struct {
		Summary  string `json:"summary"`
		Evidence string `json:"evidence,omitempty"`
	}

	type bailianLowlight struct {
		Summary   string `json:"summary"`
		RiskLevel string `json:"risk_level,omitempty"`
		Evidence  string `json:"evidence,omitempty"`
	}

	type bailianEntity struct {
		Type    string `json:"type"`
		Name    string `json:"name"`
		Context string `json:"context,omitempty"`
	}

	type bailianResult struct {
		Summary    string            `json:"summary"`
		Highlights []bailianHighlight `json:"highlights"`
		Lowlights  []bailianLowlight  `json:"lowlights"`
		KeyEntities []bailianEntity   `json:"key_entities"`
	}

	var br bailianResult
	if err := json.Unmarshal([]byte(raw), &br); err != nil {
		log.Printf("[analysis] 解析百炼响应 JSON 失败，fallback 到规则分析: %v, raw=%s", err, raw)
		return ruleBasedAnalyze(trimmed)
	}

	// 将百炼返回的结构映射到通用 Result 结构。
	var highlights []Highlight
	if br.Summary != "" {
		// 将整体 summary 作为一个高层级高亮点暴露出来。
		highlights = append(highlights, Highlight{
			Summary: br.Summary,
		})
	}
	for _, h := range br.Highlights {
		if strings.TrimSpace(h.Summary) == "" {
			continue
		}
		highlights = append(highlights, Highlight{
			Summary:  h.Summary,
			Evidence: h.Evidence,
		})
	}

	var lowlights []Lowlight
	for _, l := range br.Lowlights {
		if strings.TrimSpace(l.Summary) == "" {
			continue
		}
		lowlights = append(lowlights, Lowlight{
			Summary:   l.Summary,
			RiskLevel: l.RiskLevel,
			Evidence:  l.Evidence,
		})
	}

	var entities []Entity
	for _, e := range br.KeyEntities {
		if strings.TrimSpace(e.Name) == "" {
			continue
		}
		entities = append(entities, Entity{
			Type:    e.Type,
			Name:    e.Name,
			Context: e.Context,
		})
	}

	// 如果模型返回的结构过于空洞，退回规则分析，避免前端看到“什么都没有”。
	if len(highlights) == 0 && len(lowlights) == 0 && len(entities) == 0 {
		log.Printf("[analysis] 百炼响应字段均为空，fallback 到规则分析，raw=%s", raw)
		return ruleBasedAnalyze(trimmed)
	}

	return Result{
		Highlights: highlights,
		Lowlights:  lowlights,
		Entities:   entities,
	}
}

// ruleBasedAnalyze 使用一组简单的启发式规则从原始文本中提取高亮点、低亮点和实体。
// 设计目标：
// - 逻辑稳定且完全可预测，便于单元测试；
// - 不追求“聪明”，只追求让前端有“看起来合理”的 demo 数据。
func ruleBasedAnalyze(transcript string) Result {
	sentences := splitSentences(transcript)

	var highlights []Highlight
	var lowlights []Lowlight

	for _, s := range sentences {
		sTrimmed := strings.TrimSpace(s)
		if sTrimmed == "" {
			continue
		}

		lower := strings.ToLower(sTrimmed)

		if containsAny(lower, []string{"strong", "strength", "good at", "improved", "ownership"}) {
			highlights = append(highlights, Highlight{
				Summary:  summarizeSentence(sTrimmed),
				Evidence: sTrimmed,
			})
		}

		if containsAny(lower, []string{"weak", "lack", "concern", "risk", "issue"}) {
			lowlights = append(lowlights, Lowlight{
				Summary:   summarizeSentence(sTrimmed),
				RiskLevel: "medium",
				Evidence:  sTrimmed,
			})
		}
	}

	entities := extractEntities(transcript)

	return Result{
		Highlights: highlights,
		Lowlights:  lowlights,
		Entities:   entities,
	}
}

// splitSentences 按常见的句子分隔符进行粗略切分。
func splitSentences(text string) []string {
	// 将换行视作句子分隔，便于处理多行 transcript。
	replacer := strings.NewReplacer("\n", ". ", "?", ". ", "!", ". ")
	normalized := replacer.Replace(text)
	parts := strings.Split(normalized, ".")
	return parts
}

// containsAny 判断字符串 s 是否包含 keywords 中的任意一个子串。
func containsAny(s string, keywords []string) bool {
	for _, kw := range keywords {
		if kw == "" {
			continue
		}
		if strings.Contains(s, kw) {
			return true
		}
	}
	return false
}

// summarizeSentence 对原始句子做一个非常简单的 summary：
// 目前只是做 trim，并在必要时截断长度，避免过长。
func summarizeSentence(s string) string {
	const maxLen = 120
	if len(s) <= maxLen {
		return s
	}
	// 简单截断，避免截断在空串之前。
	return strings.TrimSpace(s[:maxLen]) + "..."
}

// extractEntities 使用一个简单的正则从文本中提取以大写字母开头的连续单词，
// 并根据简单规则推断实体类型。
func extractEntities(text string) []Entity {
	// 匹配 "Alice", "Alice Zhang", "Example Corp" 这类片段
	re := regexp.MustCompile(`\b[A-Z][a-z]+(?:\s+[A-Z][a-z]+)*\b`)
	matches := re.FindAllString(text, -1)
	if len(matches) == 0 {
		return nil
	}

	seen := make(map[string]struct{})
	var entities []Entity

	for _, m := range matches {
		name := strings.TrimSpace(m)
		if name == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}

		entityType := classifyEntity(name)

		entities = append(entities, Entity{
			Type: entityType,
			Name: name,
			// MVP 阶段 context 先留空；后续可以用窗口截取上下文。
			Context: "",
		})
	}

	return entities
}

// classifyEntity 根据名称做一个非常粗糙的实体类型分类。
func classifyEntity(name string) string {
	lower := strings.ToLower(name)

	// 简单技术关键字
	technologyKeywords := []string{
		"golang", "go", "kubernetes", "docker", "redis", "mysql", "postgres",
	}
	for _, kw := range technologyKeywords {
		if strings.Contains(lower, kw) {
			return "technology"
		}
	}

	// 简单组织后缀
	if strings.Contains(name, " Inc") || strings.Contains(name, " Corp") || strings.Contains(name, " Ltd") {
		return "organization"
	}

	// 否则作为 person 的近似，保证前端有可展示的类型
	return "person"
}

