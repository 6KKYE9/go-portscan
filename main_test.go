package main

import (
	"net"
	"testing"
)

func TestScanFindsOpenPort(t *testing.T) {
	// 起一个临时监听端口
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("监听失败: %v", err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port

	open := scanRange("127.0.0.1", port, port, 300, 10)
	found := false
	for _, p := range open {
		if p == port {
			found = true
		}
	}
	if !found {
		t.Fatalf("应发现开放端口 %d，实际: %v", port, open)
	}
}

func TestScanClosedPort(t *testing.T) {
	// 使用一个不太可能开放的端口范围（仅探测本机一个高位随机端口的对端）
	open := scanRange("127.0.0.1", 1, 1, 100, 5)
	// 端口 1 通常关闭，期望为空（环境允许则）
	if len(open) != 0 {
		t.Fatalf("端口 1 不应开放: %v", open)
	}
}
