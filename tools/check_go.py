#!/usr/bin/env python3
"""編譯並執行手冊與語法練習本裡的每一段 Go 程式。

手冊：標了「// → 值」的那一行，實際印出來的必須就是那個值。
練習本：輸出必須和頁面上的「預期輸出」完全相同。
（熱題 100 與 HackerRank 的解答由 go test 檢查。）
"""
import html
import os
import re
import subprocess
import sys
import tempfile
from concurrent.futures import ThreadPoolExecutor

sys.dont_write_bytecode = True
from build_go import CONTENT, ROOT, imports_of, load_drills, read


def program(code):
    if "func main()" not in code:
        code = "func main() {\n" + code + "}\n"
    return "package main\nimport (\n" + "".join(f'"{p}"\n' for p in imports_of(code)) + ")\n" + code


def run(src):
    """回傳 (錯誤訊息, 輸出)；手冊片段沒用到的變數自動補 _ = x"""
    with tempfile.TemporaryDirectory() as d:
        with open(d + "/go.mod", "w") as f:
            f.write("module snippet\n\ngo 1.22\n")
        for _ in range(6):
            with open(d + "/main.go", "w", encoding="utf-8") as f:
                f.write(src)
            p = subprocess.run(["go", "build", "-gcflags=-e", "-o", "a", "."], cwd=d, capture_output=True, text=True)
            if p.returncode == 0:
                break
            unused = re.findall(r"main\.go:(\d+):\d+: declared and not used: (\w+)", p.stderr)
            other = [l for l in p.stderr.splitlines() if l.strip() and l[0] != "#" and "declared and not used" not in l]
            if other or not unused:
                return p.stderr, ""
            lines = src.split("\n")
            for ln, v in sorted(unused, key=lambda x: -int(x[0])):
                lines.insert(int(ln), "_ = " + v)
            src = "\n".join(lines)
        p = subprocess.run(["./a"], cwd=d, capture_output=True, text=True, stdin=subprocess.DEVNULL, timeout=20)
        return (p.stderr or "執行失敗") if p.returncode else "", p.stdout


def handbook_jobs():
    bl = re.findall(r'<script type="text/plain" class="go" data-wrap="(\w+)">\n(.*?)</script>', read(CONTENT, "handbook.html"), re.S)
    nodes = next(c for w, c in bl if w == "defs")
    hp = next(c for w, c in bl if w == "full" and "type minHeap" in c)
    pre = {"top": "", "defs": "", "node": nodes, "heap": hp[hp.index("type item"):hp.index("func main")]}
    for w, c in bl:
        if w == "shell":
            continue
        src = c if w == "full" else program(c) if w == "body" else program(pre[w] + c + "\nfunc main() {}\n")
        yield c, src


def main():
    bad = values = 0
    with ThreadPoolExecutor(min(6, os.cpu_count() or 2)) as ex:
        jobs = list(handbook_jobs())
        for (code, _), (err, out) in zip(jobs, ex.map(lambda j: run(j[1]), jobs)):
            name = code.strip().split("\n")[0]
            if err:
                bad += 1
                print("手冊片段失敗：", name, "\n", err[:600])
                continue
            lines = [l.rstrip() for l in out.split("\n")]
            for m in re.finditer(r"// → ([^\n]*)", code):
                values += 1
                want = m.group(1).split("：")[0].rstrip()
                if want not in lines:
                    bad += 1
                    print("手冊標註不符：", name, "標註", repr(want), "實際", lines)
        ans, only = load_drills()
        page = read(ROOT, "syntax-drills.html")
        exp = {re.search(r'data-id="([^"]+)"', a).group(1): html.unescape(re.search(r'<div class="exp">.*?<pre>(.*?)</pre>', a, re.S).group(1))
               for a in re.findall(r'<article class="prob drill".*?</article>', page, re.S)}
        drills = [(k, v["code"], exp[k]) for k, v in ans.items()] + [(d["id"], d["code"], d["exp"]) for d in only]
        for (did, _, want), (err, out) in zip(drills, ex.map(lambda d: run(program(d[1])), drills)):
            if err or out.rstrip("\n") != want:
                bad += 1
                print("練習", did, "不符：", err[:400] or repr(out), "預期", repr(want))
    print(f"手冊 {len(jobs)} 段、標註 {values} 處；練習 {len(drills)} 題；問題 {bad} 個")
    sys.exit(bad > 0)


if __name__ == "__main__":
    main()
