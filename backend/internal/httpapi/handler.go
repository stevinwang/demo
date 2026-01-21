package httpapi

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/example/interview-summary-backend/internal/analysis"
)

type analyzeRequest struct {
	Transcript string `json:"transcript"`
}

// AnalyzeHandler 处理 /api/analyze 请求。
//
// 请求:
//   POST /api/analyze
//   Content-Type: application/json
//   Body: { "transcript": "..." }
//
// 响应:
//   200 OK
//   Body: { "highlights": [...], "lowlights": [...], "entities": [...] }
func AnalyzeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		log.Printf("[http] %s %s -> 405 Method Not Allowed", r.Method, r.URL.Path)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("[http] 读取请求体失败: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var req analyzeRequest
	if err := json.Unmarshal(body, &req); err != nil {
		log.Printf("[http] 解析 JSON 失败: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	log.Printf("[http] /api/analyze 收到请求，transcriptLen=%d", len(req.Transcript))

	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	if err := enc.Encode(analysis.AnalyzeTranscript(req.Transcript)); err != nil {
		log.Printf("[http] 响应编码失败: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
}

