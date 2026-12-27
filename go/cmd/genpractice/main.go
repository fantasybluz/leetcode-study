// genpractice 從解答產生練習骨架：保留函式簽名與測試，把實作換成 panic("TODO")。
//
//	go run ./cmd/genpractice                          補上缺少的題目，已存在的練習檔絕不覆寫
//	go run ./cmd/genpractice -reset p0001_two_sum     把這一題還原成空白骨架（會丟掉你寫的內容）
//
// 要在 go/ 目錄底下執行。
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"html"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const todo = "{\n\tpanic(\"TODO: 在這裡寫你的解法\")\n}"

func main() {
	log.SetFlags(0)
	reset := flag.String("reset", "", "要還原成空白骨架的題目資料夾名稱")
	flag.Parse()

	found, created := false, 0
	for _, set := range []struct{ name, file, page string }{
		{"top100", "solution.go", "../leetcode-top100.html"},
		{"hackerrank", "main.go", "../hackerrank-kit.html"},
	} {
		titles := readTitles(set.page)
		dirs, _ := filepath.Glob(filepath.Join(set.name, "*"))
		if len(dirs) == 0 {
			log.Fatalf("找不到 %s/，請在 go/ 目錄底下執行", set.name)
		}
		for _, dir := range dirs {
			dst, slug := filepath.Join("practice", dir), filepath.Base(dir)
			target := filepath.Join(dst, set.file)
			if slug == *reset {
				found = true
			} else if _, err := os.Stat(target); err == nil {
				copyTests(dir, dst) // 測試可以更新，練習檔不動
				continue
			}
			id, _ := strconv.Atoi(regexp.MustCompile(`\d+`).FindString(slug))
			head := titles[id] + "// 測試：go test ./" + filepath.ToSlash(dst) + "\n"
			write(target, stub(filepath.Join(dir, set.file), head))
			copyTests(dir, dst)
			created++
		}
	}
	if *reset != "" && !found {
		log.Fatalf("沒有這一題：%s", *reset)
	}
	fmt.Printf("產生 %d 題骨架\n", created)
}

// 從網頁讀出題號對應的題名與連結，寫在骨架開頭
func readTitles(page string) map[int]string {
	b, err := os.ReadFile(page)
	if err != nil {
		log.Fatal(err)
	}
	res := map[int]string{}
	art := regexp.MustCompile(`(?s)<article class="prob" id="p\d+" data-id="(\d+)" data-diff="([^"]*)".*?<h3>(.*?)</h3>.*?</article>`)
	link := regexp.MustCompile(`href="(https://(?:leetcode\.com|www\.hackerrank\.com)/[^"]*)"`)
	tag := regexp.MustCompile(`<[^>]*>`)
	for _, m := range art.FindAllStringSubmatch(string(b), -1) {
		id, _ := strconv.Atoi(m[1])
		title := strings.Join(strings.Fields(html.UnescapeString(tag.ReplaceAllString(m[3], " "))), " ")
		res[id] = fmt.Sprintf("// %d. %s（%s）\n", id, title, m[2])
		if l := link.FindStringSubmatch(m[0]); l != nil {
			res[id] += "// 題目：" + l[1] + "\n"
		}
	}
	return res
}

func copyTests(src, dst string) {
	for _, pat := range []string{"*_test.go", "types.go", "testdata/*"} {
		files, _ := filepath.Glob(filepath.Join(src, pat))
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				log.Fatal(err)
			}
			rel, _ := filepath.Rel(src, f)
			write(filepath.Join(dst, rel), b)
		}
	}
}

func write(path string, b []byte) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		log.Fatal(err)
	}
}

// 方法所屬的型別名稱；一般函式回傳空字串
func recv(f *ast.FuncDecl) string {
	if f.Recv == nil {
		return ""
	}
	t := f.Recv.List[0].Type
	if p, ok := t.(*ast.StarExpr); ok {
		t = p.X
	}
	return t.(*ast.Ident).Name
}

func stub(path, head string) []byte {
	src, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil {
		log.Fatal(err)
	}
	text := func(from, to token.Pos) string {
		return string(src[fset.Position(from).Offset:fset.Position(to).Offset])
	}

	var funcs []*ast.FuncDecl
	types := map[string]*ast.GenDecl{}
	for _, d := range file.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			funcs = append(funcs, d)
		case *ast.GenDecl:
			if d.Tok == token.TYPE {
				types[d.Specs[0].(*ast.TypeSpec).Name.Name] = d
			}
		}
	}

	isTodo := map[*ast.FuncDecl]bool{} // 要讓使用者自己寫的函式
	emptyTypes := false                // 設計類題目：欄位也留給使用者想
	keep := map[ast.Node]bool{}
	if file.Name.Name != "main" {
		entry := funcs[0]
		isTodo[entry] = true
		if entry.Name.Name == "Constructor" {
			emptyTypes = true
			owner := entry.Type.Results.List[0].Type.(*ast.Ident).Name
			keep[types[owner]] = true
			for _, f := range funcs {
				isTodo[f] = isTodo[f] || recv(f) == owner && f.Name.IsExported()
			}
		}
	} else {
		var mainFn *ast.FuncDecl
		for _, f := range funcs {
			if f.Name.Name == "main" {
				mainFn = f
			}
			isTodo[f] = strings.Contains(f.Doc.Text(), "HackerRank")
			emptyTypes = emptyTypes || isTodo[f]
		}
		emptyTypes = !emptyTypes // 沒有標記的就是「實作型別」的題目
		if emptyTypes {
			for _, f := range funcs {
				isTodo[f] = f != mainFn && f.Name.Name != "readInts" && f.Name.Name != "printInts"
			}
		}
		// 只留 main 用得到的東西；要自己寫的函式只看簽名，不看實作
		var visit func(n ast.Node)
		visit = func(n ast.Node) {
			ast.Inspect(n, func(n ast.Node) bool {
				id, ok := n.(*ast.Ident)
				if !ok {
					return true
				}
				if d := types[id.Name]; d != nil && !keep[d] {
					keep[d] = true
					if !emptyTypes { // 用到型別就連方法一起留（例如堆積的五個方法）
						visit(d)
						for _, f := range funcs {
							if recv(f) == id.Name && !keep[f] {
								keep[f] = true
								visit(f.Type)
								visit(f.Body)
							}
						}
					}
				}
				for _, f := range funcs {
					if f.Name.Name == id.Name && !keep[f] {
						keep[f] = true
						visit(f.Type)
						if !isTodo[f] {
							visit(f.Body)
						}
					}
				}
				return true
			})
		}
		keep[mainFn] = true
		visit(mainFn.Body)
	}

	var body bytes.Buffer
	for _, d := range file.Decls {
		switch d := d.(type) {
		case *ast.GenDecl:
			if !keep[d] {
				continue
			}
			if emptyTypes {
				fmt.Fprintf(&body, "\ntype %s struct {\n\t// TODO: 需要哪些欄位？\n}\n", d.Specs[0].(*ast.TypeSpec).Name.Name)
			} else {
				fmt.Fprintf(&body, "\n%s\n", text(d.Pos(), d.End()))
			}
		case *ast.FuncDecl:
			switch {
			case isTodo[d] && (keep[d] || file.Name.Name != "main"):
				doc := ""
				if d.Doc != nil && strings.Contains(d.Doc.Text(), "HackerRank") {
					doc = text(d.Doc.Pos(), d.Doc.End()) + "\n"
				}
				fmt.Fprintf(&body, "\n%s%s %s\n", doc, strings.TrimSpace(text(d.Type.Func, d.Body.Lbrace)), todo)
			case keep[d]:
				from := d.Pos()
				if d.Doc != nil {
					from = d.Doc.Pos()
				}
				fmt.Fprintf(&body, "\n%s\n", text(from, d.End()))
			}
		}
	}

	var out bytes.Buffer
	fmt.Fprintf(&out, "%s\npackage %s\n", head, file.Name.Name)
	imports := ""
	for _, im := range file.Imports {
		p, _ := strconv.Unquote(im.Path.Value)
		if regexp.MustCompile(`\b` + filepath.Base(p) + `\.\w`).Match(body.Bytes()) {
			imports += "\t" + im.Path.Value + "\n"
		}
	}
	if imports != "" {
		fmt.Fprintf(&out, "\nimport (\n%s)\n", imports)
	}
	out.Write(body.Bytes())
	res, err := format.Source(out.Bytes())
	if err != nil {
		log.Fatalf("%s: %v\n%s", path, err, out.Bytes())
	}
	return res
}
