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
			k := strings.TrimSpace(line[:eq])
			// shell 风格的 "export KEY=v" 也要认，键名两边的空格得去掉
			k = strings.TrimSpace(strings.TrimPrefix(k, "export "))
			if k != "" {
				keys = append(keys, k)
			}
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
		// 注释行里带 = 的（像 "# a=b"）以前会被当成键，渲染成 "# a="，把注释吃掉了
		if eq := strings.Index(line, "="); eq > 0 && !strings.HasPrefix(strings.TrimSpace(line), "#") {
			b.WriteString(line[:eq])
			b.WriteString("=\n")
		} else {
			b.WriteString(line)
			b.WriteString("\n")
		}
	}
	return b.String()
}

// readAll 只读一遍文件，并且把错误真的返回出去。
// 之前是先 Open 判存在、再 ReadFile 读一遍，读的错误还被丢了。
func readAll(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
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
		text, err := readAll(flag.Arg(0))
		if err != nil {
			fmt.Fprintln(os.Stderr, "读取失败:", err)
			os.Exit(1)
		}
		for _, k := range extractKeys(text) {
			fmt.Println(k)
		}
		return
	}

	if *tmpl == "" {
		fmt.Fprintln(os.Stderr, "需提供 -tmpl 模板文件")
		os.Exit(1)
	}
	text, err := readAll(*tmpl)
	if err != nil {
		fmt.Fprintln(os.Stderr, "读取模板失败:", err)
		os.Exit(1)
	}
	fmt.Print(renderTemplate(text))
}
