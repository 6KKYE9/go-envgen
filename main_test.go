package main

import (
	"strings"
	"testing"
)

func TestExtractKeys(t *testing.T) {
	text := "# 注释\nDB_HOST=localhost\n\nDB_PORT=5432\n=空键"
	keys := extractKeys(text)
	if len(keys) != 2 {
		t.Fatalf("期望 2 个键，实际 %v", keys)
	}
	if keys[0] != "DB_HOST" || keys[1] != "DB_PORT" {
		t.Fatalf("键名解析错误: %v", keys)
	}
}

func TestRenderTemplate(t *testing.T) {
	out := renderTemplate("NAME=服务名\nPORT=端口")
	if strings.Contains(out, "服务名") {
		t.Fatal("渲染后不应保留注释内容")
	}
	if !strings.Contains(out, "NAME=\n") {
		t.Fatalf("渲染结果异常: %q", out)
	}
}
