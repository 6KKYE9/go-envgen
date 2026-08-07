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

// "export KEY=v" 和键名两边的空格以前都没处理，会拿到 "export KEY" 或 "KEY "
func TestExtractKeysExportAndSpaces(t *testing.T) {
	keys := extractKeys("export DB_HOST=localhost\n  DB_PORT = 5432\n")
	if len(keys) != 2 {
		t.Fatalf("期望 2 个键，实际 %v", keys)
	}
	if keys[0] != "DB_HOST" || keys[1] != "DB_PORT" {
		t.Fatalf("键名没清理干净: %v", keys)
	}
}

// 注释行里带 = 的，以前会被当成键渲染成 "# a="，注释内容直接没了
func TestRenderTemplateKeepsCommentWithEqual(t *testing.T) {
	out := renderTemplate("# 例子 a=b\nNAME=服务名\n")
	if !strings.Contains(out, "# 例子 a=b") {
		t.Fatalf("注释行被改写了: %q", out)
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
