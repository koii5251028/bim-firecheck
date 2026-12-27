// Package server 负责 HTTP 路由：把请求路径对应到处理函数。
package server

import (
	"encoding/json"
	"net/http"
	"time"
)

// New 创建 API 服务的 HTTP 处理器。之后的上传、任务查询、审查报告，都会作为路由加在这里。
func New(version string) http.Handler {
	mux := http.NewServeMux()
	started := time.Now()

	// Go 1.22 起，标准库的路由支持「方法 + 路径」的写法，不用第三方框架也能区分 GET/POST
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"status":         "ok",
			"version":        version,
			"uptime_seconds": int(time.Since(started).Seconds()),
		})
	})

	return mux
}

// writeJSON 把任意数据编码成 JSON 写回响应。
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v) // 写响应出错时客户端多半已断开，这里不再处理
}
