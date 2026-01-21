package analysis

import (
	"errors"
	"testing"
)

func TestAnalyzeTranscript_WithEmptyTranscript_ReturnsEmptyResult(t *testing.T) {
	// 确保本用例不依赖外部百炼调用，直接使用规则分析逻辑。
	resetCallBailianMock()
	result := AnalyzeTranscript("")

	if len(result.Highlights) != 0 {
		t.Errorf("expected no highlights, got %d", len(result.Highlights))
	}
	if len(result.Lowlights) != 0 {
		t.Errorf("expected no lowlights, got %d", len(result.Lowlights))
	}
	if len(result.Entities) != 0 {
		t.Errorf("expected no entities, got %d", len(result.Entities))
	}
}

func TestAnalyzeTranscript_WithHighlightKeywords_ExtractsHighlight(t *testing.T) {
	transcript := "The candidate is very strong in system design."
	resetCallBailianMock()
	result := AnalyzeTranscript(transcript)

	if len(result.Highlights) != 1 {
		t.Fatalf("expected 1 highlight, got %d", len(result.Highlights))
	}
	if result.Highlights[0].Evidence == "" {
		t.Errorf("expected evidence to be non-empty")
	}
}

func TestAnalyzeTranscript_WithLowlightKeywords_ExtractsLowlight(t *testing.T) {
	transcript := "The candidate is weak in Kubernetes and lacks production experience."
	resetCallBailianMock()
	result := AnalyzeTranscript(transcript)

	if len(result.Lowlights) != 1 {
		t.Fatalf("expected 1 lowlight, got %d", len(result.Lowlights))
	}
	ll := result.Lowlights[0]
	if ll.RiskLevel != "medium" {
		t.Errorf("expected risk level 'medium', got %q", ll.RiskLevel)
	}
	if ll.Evidence == "" {
		t.Errorf("expected evidence to be non-empty")
	}
}

func TestAnalyzeTranscript_WithMixedKeywords_ExtractsHighlightAndLowlight(t *testing.T) {
	transcript := `
	The candidate shows strong ownership and improved reliability of the system.
However, there is a concern about limited experience with large scale traffic.
`
	resetCallBailianMock()
	result := AnalyzeTranscript(transcript)

	if len(result.Highlights) == 0 {
		t.Errorf("expected at least 1 highlight, got %d", len(result.Highlights))
	}
	if len(result.Lowlights) == 0 {
		t.Errorf("expected at least 1 lowlight, got %d", len(result.Lowlights))
	}
}

func TestAnalyzeTranscript_ExtractsEntitiesFromCapitalizedWords(t *testing.T) {
	transcript := `
	Alice Zhang worked at Example Corp and used Kubernetes and Go to build services.
`
	resetCallBailianMock()
	result := AnalyzeTranscript(transcript)

	if len(result.Entities) == 0 {
		t.Fatalf("expected at least 1 entity, got 0")
	}

	// 只做一个弱断言：至少能找到一个名为 "Alice Zhang" 或 "Example Corp" 的实体即可
	found := false
	for _, e := range result.Entities {
		if e.Name == "Alice Zhang" || e.Name == "Example Corp" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected to find entity 'Alice Zhang' or 'Example Corp', got %+v", result.Entities)
	}
}

// --- 新增：针对百炼 JSON 解析与 fallback 的单元测试 ---

// 保存原始函数，便于测试后恢复。
var originalCallBailianFunc = callBailianFunc

// resetCallBailianMock 在每个测试开始时调用，恢复默认行为：
// 默认行为是返回错误，从而触发规则分析逻辑（与此前实现一致）。
func resetCallBailianMock() {
	callBailianFunc = func(transcript string) (string, error) {
		return "", errors.New("mock bailian disabled in unit test")
	}
}

func TestAnalyzeTranscript_UsesBailianJSONWhenValid(t *testing.T) {
	defer func() { callBailianFunc = originalCallBailianFunc }()

	mockJSON := `{
  "summary": "候选人整体表现不错。",
  "highlights": [
    {
      "summary": "技术基础扎实。",
      "evidence": "He has solid understanding of data structures."
    }
  ],
  "lowlights": [
    {
      "summary": "系统设计经验稍弱。",
      "risk_level": "medium",
      "evidence": "Limited exposure to large-scale distributed systems."
    }
  ],
  "key_entities": [
    {
      "type": "technology",
      "name": "Go",
      "context": "主要使用的后端语言"
    }
  ]
}`

	callBailianFunc = func(transcript string) (string, error) {
		return mockJSON, nil
	}

	result := AnalyzeTranscript("dummy transcript")

	if len(result.Highlights) == 0 {
		t.Fatalf("expected at least 1 highlight from bailian, got 0")
	}
	if result.Highlights[0].Summary != "候选人整体表现不错。" {
		t.Errorf("unexpected summary highlight: %q", result.Highlights[0].Summary)
	}
	if len(result.Lowlights) != 1 {
		t.Fatalf("expected 1 lowlight from bailian, got %d", len(result.Lowlights))
	}
	if len(result.Entities) != 1 || result.Entities[0].Name != "Go" {
		t.Errorf("expected one entity 'Go' from bailian, got %+v", result.Entities)
	}
}

func TestAnalyzeTranscript_FallbackToRuleBasedWhenBailianReturnsInvalidJSON(t *testing.T) {
	defer func() { callBailianFunc = originalCallBailianFunc }()

	// 返回无法解析的 JSON，触发 fallback。
	callBailianFunc = func(transcript string) (string, error) {
		return "this is not valid json", nil
	}

	transcript := "The candidate is very strong in system design."
	result := AnalyzeTranscript(transcript)

	if len(result.Highlights) == 0 {
		t.Fatalf("expected highlights from rule-based analysis after fallback, got 0")
	}
	if result.Highlights[0].Evidence == "" {
		t.Errorf("expected non-empty evidence from rule-based analysis")
	}
}

