package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/example/interview-summary-backend/internal/httpapi"
)

func main() {
	mux := http.NewServeMux()

	// API 路由
	mux.Handle("/api/analyze", http.HandlerFunc(httpapi.AnalyzeHandler))

	// 静态前端：假设从 backend 目录运行 `go run ./cmd/server`
	// 前端代码放在项目根目录下的 frontend/
	frontendDir := resolveFrontendDir()
	fileServer := http.FileServer(http.Dir(frontendDir))
	mux.Handle("/", fileServer)

	addr := ":8080"
	log.Printf("server listening on %s, serving frontend from %s", addr, frontendDir)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

// resolveFrontendDir 尝试根据当前工作目录推导 frontend 目录位置。
func resolveFrontendDir() string {
	wd, err := os.Getwd()
	if err != nil {
		return "../frontend"
	}

	// 典型情况：当前工作目录为 .../demo/backend
	// 我们希望指向 .../demo/frontend
	parent := filepath.Dir(wd)
	candidate := filepath.Join(parent, "frontend")
	if _, err := os.Stat(candidate); err == nil {
		return candidate
	}

	// 退而求其次
	return "../frontend"
}

