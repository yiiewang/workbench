// workbench 个人开发平台入口
package main

import (
	"flag"
	"log/slog"
	"net"
	"os"
	"strconv"
	"strings"

	"github.com/kataras/iris/v12"
)

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

// run 解析参数并启动服务。
func run() error {
	configPath := flag.String("config", "config.yaml", "path to config YAML file")
	flag.Parse()
	return runWith(*configPath, func(app *iris.Application, addr string) error {
		return app.Run(iris.Addr(addr), iris.WithoutServerError(iris.ErrServerClosed))
	})
}

// parseLogLevel 将配置字符串转为 slog.Level，默认 info。
func parseLogLevel(s string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// listenAddr 按 host:port 规则拼接监听地址（IPv6 字面量加方括号）。
func listenAddr(host string, port int) string {
	return net.JoinHostPort(host, strconv.Itoa(port))
}

// serverLogURL 生成启动日志中的可读 URL：空 host 回退 localhost，其余按 host:port 规则拼接。
func serverLogURL(host string, port int) string {
	if host == "" {
		host = "localhost"
	}
	return "http://" + listenAddr(host, port)
}
