// go-envgen 根据一份模板（KEY=说明）生成 .env 文件骨架，
// 或反过来从已有 .env 抽取键名清单。-keys 模式只输出键名。
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

// extractKeys 从 .env 内容里取出所有键名（跳过空行和注释）。
func extractKeys(text string) []string {
	var keys []string
	sc := bufio.NewScanner(strings.NewReader(text))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if eq := strings.Index(line, "="); eq > 0 {
			keys = append(keys, line[:eq])
		}
	}
	return keys
}

// renderTemplate 把模板里 "KEY=注释" 渲染成 "KEY=" 骨架，其余行原样输出。
func renderTemplate(text string) string {
	var b strings.Builder
	sc := bufio.NewScanner(strings.NewReader(text))
	for sc.Scan() {
		line := sc.Text()
		if eq := strings.Index(line, "="); eq > 0 {
			b.WriteString(line[:eq])
			b.WriteString("=\n")
		} else {
			b.WriteString(line)
			b.WriteString("\n")
		}
	}
	return b.String()
}

func main() {
	tmpl := flag.String("tmpl", "", "模板文件：每行 KEY=注释")
	keys := flag.Bool("keys", false, "只输出 .env 文件的键名")
	flag.Parse()

	if *keys {
		if flag.NArg() < 1 {
			fmt.Fprintln(os.Stderr, "用法: go-envgen -keys <文件.env>")
			os.Exit(1)
		}
		f, err := os.Open(flag.Arg(0))
		if err != nil {
			fmt.Fprintln(os.Stderr, "打开失败:", err)
			os.Exit(1)
		}
		defer f.Close()
		data, _ := os.ReadFile(flag.Arg(0))
		for _, k := range extractKeys(string(data)) {
			fmt.Println(k)
		}
		return
	}

	if *tmpl == "" {
		fmt.Fprintln(os.Stderr, "需提供 -tmpl 模板文件")
		os.Exit(1)
	}
	f, err := os.Open(*tmpl)
	if err != nil {
		fmt.Fprintln(os.Stderr, "打开模板失败:", err)
		os.Exit(1)
	}
	defer f.Close()
	data, _ := os.ReadFile(*tmpl)
	fmt.Print(renderTemplate(string(data)))
}
