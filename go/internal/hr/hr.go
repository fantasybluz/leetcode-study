// Package hr 幫 HackerRank 題目做測試：把 testdata/*.in 餵給 main()，再和同名的 .out 比對。
package hr

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	childEnv = "HR_RUN_MAIN"
	limit    = 10 * time.Second
)

// Run 對 testdata 裡的每組測資執行一次 mainFn，只能由 TestSolution 呼叫。
// 每組都另開一個程序（重新執行測試程式自己），所以全域變數不會殘留到下一組，和真正送出時一樣。
func Run(t *testing.T, mainFn func()) {
	t.Helper()
	if os.Getenv(childEnv) != "" { // 這是被重新執行的子程序：只跑 main
		mainFn()
		os.Exit(0)
	}
	files, _ := filepath.Glob("testdata/*.in")
	if len(files) == 0 {
		t.Fatal("找不到 testdata/*.in")
	}
	for _, in := range files {
		input, err := os.ReadFile(in)
		if err != nil {
			t.Fatal(err)
		}
		want, err := os.ReadFile(strings.TrimSuffix(in, ".in") + ".out")
		if err != nil {
			t.Fatal(err)
		}
		t.Run(filepath.Base(in), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), limit)
			defer cancel()
			var stdout, stderr bytes.Buffer
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestSolution$")
			cmd.Env = append(os.Environ(), childEnv+"=1")
			cmd.Stdin, cmd.Stdout, cmd.Stderr = bytes.NewReader(input), &stdout, &stderr
			err := cmd.Run()
			switch {
			case ctx.Err() != nil:
				t.Errorf("超過 %v 還沒結束，可能是無窮迴圈\n--- 輸入\n%s", limit, input)
			case err != nil:
				t.Errorf("執行失敗：%v\n%s", err, stderr.String())
			case normalize(stdout.String()) != normalize(string(want)):
				t.Errorf("輸出不同\n--- 輸入\n%s\n--- 你的輸出\n%s\n--- 預期輸出\n%s", input, stdout.String(), want)
			}
		})
	}
}

// 忽略行尾空白與結尾空行
func normalize(s string) string {
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \t")
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}
