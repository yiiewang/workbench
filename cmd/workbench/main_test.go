package main

import (
	"errors"
	"net"
	"strconv"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestListenAddr 验证 listenAddr 对空 host、IPv4 loopback 与 IPv6 loopback 的拼接契约：
// 空 host 保持 ":port"，IPv4 输出 "127.0.0.1:port"，IPv6 字面量必须带方括号 "[::1]:port"；
// 防止旧 fmt.Sprintf("%s:%d", host, port) 在 ::1 下生成非法监听地址 ::1:<port> 的回归（DEL-013 F-01）。
func TestListenAddr(t *testing.T) {
	cases := []struct {
		name string
		host string
		port int
		want string
	}{
		{name: "empty_host_binds_all_interfaces", host: "", port: 8080, want: ":8080"},
		{name: "ipv4_loopback", host: "127.0.0.1", port: 18080, want: "127.0.0.1:18080"},
		{name: "ipv6_loopback_bracketed", host: "::1", port: 18080, want: "[::1]:18080"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, listenAddr(tc.host, tc.port))
		})
	}
}

// TestListenAddrIPv6LoopbackBind 验证 listenAddr("::1", 0) 生成地址可被 net.Listen 实际绑定为 IPv6 loopback，
// 且绑定结果可拆分、主机为 IPv6 loopback、端口为有效正数；仅当环境缺乏 IPv6 支持时跳过，
// 防止旧非法拼接产生的绑定错误被 Skip 掩盖（DEL-013 F-01 回归）。
func TestListenAddrIPv6LoopbackBind(t *testing.T) {
	addr := listenAddr("::1", 0)
	host, port, err := net.SplitHostPort(addr)
	require.NoError(t, err, "listenAddr(\"::1\", 0) must be a valid host:port")
	assert.Equal(t, "::1", host)
	_, err = strconv.Atoi(port)
	require.NoError(t, err, "port %q must be numeric", port)

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		if errors.Is(err, syscall.EAFNOSUPPORT) || errors.Is(err, syscall.EADDRNOTAVAIL) || errors.Is(err, syscall.EPROTONOSUPPORT) {
			t.Skipf("IPv6 loopback unavailable in this environment: %v", err)
		}
		require.NoError(t, err, "listenAddr(\"::1\", 0) must be bindable")
	}
	defer func() {
		require.NoError(t, ln.Close())
	}()

	boundHost, boundPort, err := net.SplitHostPort(ln.Addr().String())
	require.NoError(t, err)
	ip := net.ParseIP(boundHost)
	require.NotNil(t, ip, "bound host %q is not an IP", boundHost)
	assert.True(t, ip.IsLoopback(), "bound host %q is not loopback", boundHost)
	assert.Nil(t, ip.To4(), "bound host %q must be IPv6", boundHost)
	assert.NotNil(t, ip.To16(), "bound host %q must be IPv6", boundHost)
	portNum, err := strconv.Atoi(boundPort)
	require.NoError(t, err, "bound port %q must be numeric", boundPort)
	assert.Greater(t, portNum, 0)
}

// TestServerLogURL 验证启动日志 URL 随 server.host 变化：空 host 回退 localhost，
// IPv4 使用 host:port，IPv6 使用带方括号的 [::1]:port；防止日志固定 localhost 与监听地址不一致（DEL-013 F-06 / DEL-020 INFO-1）。
func TestServerLogURL(t *testing.T) {
	cases := []struct {
		name string
		host string
		port int
		want string
	}{
		{name: "empty_host_falls_back_to_localhost", host: "", port: 8080, want: "http://localhost:8080"},
		{name: "ipv4_loopback", host: "127.0.0.1", port: 18080, want: "http://127.0.0.1:18080"},
		{name: "ipv6_loopback_bracketed", host: "::1", port: 18080, want: "http://[::1]:18080"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, serverLogURL(tc.host, tc.port))
		})
	}
}
