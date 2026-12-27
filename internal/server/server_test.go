package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// httptest 不用真的开端口，直接在内存里模拟一次 HTTP 请求。
func TestHealthz(t *testing.T) {
	h := New("test")

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("状态码 = %d，期望 200", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("响应不是合法 JSON：%v", err)
	}
	if body["status"] != "ok" {
		t.Errorf("status = %v，期望 ok", body["status"])
	}
}

func TestHealthzRejectsPost(t *testing.T) {
	h := New("test")

	req := httptest.NewRequest(http.MethodPost, "/healthz", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("状态码 = %d，期望 405", rec.Code)
	}
}
