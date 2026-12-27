// API 服务的入口：读配置 → 启动 HTTP 服务 → 收到退出信号时优雅关闭。
//
// 运行：go run ./cmd/api
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/koii5251028/bim-firecheck/internal/server"
)

const version = "0.0.1"

func main() {
	addr := getenv("API_ADDR", ":8080")

	srv := &http.Server{
		Addr:              addr,
		Handler:           server.New(version),
		ReadHeaderTimeout: 5 * time.Second, // 防止慢速请求一直占着连接
	}

	// 收到 Ctrl+C（SIGINT）或 docker stop（SIGTERM）时，ctx 会被取消
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// ListenAndServe 会一直阻塞，所以放进一个 goroutine 里跑
	go func() {
		slog.Info("API 服务已启动", "addr", addr, "version", version)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("启动失败", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done() // 等待退出信号

	// 优雅关闭：不再接新请求，最多等 10 秒，让正在处理的请求做完
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("关闭超时，强制退出", "err", err)
	}
	slog.Info("API 服务已停止")
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
