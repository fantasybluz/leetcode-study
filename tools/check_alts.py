#!/usr/bin/env python3
"""每一種「其他解法」都要通過和 go/ 解答完全相同的測試。

標示會超時的解法，遇到大測資跑太久可以放過，但答案錯了就算失敗，而且至少要通過一組。

全部在暫存資料夾進行，不會碰到 go/practice 裡你自己寫的內容。
HackerRank 用 go 1.20 編譯，確保沒有用到舊版沒有的語法。
加上 -keep 資料夾，可以把組好的專案留下來看。
"""
import glob
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
from concurrent.futures import ThreadPoolExecutor

sys.dont_write_bytecode = True
import alts
from build_go import ROOT, imports_of, read


def go(args, cwd):
    return subprocess.run(["go", *args], cwd=cwd, capture_output=True, text=True)


def write(path, text):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w", encoding="utf-8") as f:
        f.write(text)


def with_imports(pkg, code):
    pk = imports_of(code)
    return f"package {pkg}\n\n" + ("import (\n" + "".join(f'\t"{p}"\n' for p in pk) + ")\n\n" if pk else "") + code


def fill(stub, code):
    """把練習骨架裡的 TODO 換成這個解法"""
    body = re.sub(r"\Apackage main\n|^import \(.*?^\)\n", "", stub[stub.index("package main"):], flags=re.S | re.M)
    body = re.sub(r'(?m)(?:^//.*\n)*^func .*\{\n\tpanic\("TODO.*\n\}\n', "", body)
    for name in re.findall(r"(?m)^type (\w+)", code):
        body = re.sub(rf"(?m)(?:^//.*\n)*^type {name} (?:.*[^{{\n]|struct \{{\n(?:.*\n)*?\}})\n", "", body)
    return with_imports("main", alts.with_helpers(code) + "\n" + body)


def bundle(root):
    """把所有解法編成一個測試執行檔。macOS 會逐一檢查新的執行檔，分成兩百多個會非常慢"""
    names = sorted(os.listdir(root + "/alts"))
    for name in names:
        d = os.path.join(root, "alts", name)
        for f in glob.glob(d + "/*.go"):
            text = re.sub(r"(?m)^package \w+", "package " + name, read(f), count=1)
            os.remove(f)
            write(f.replace("_test.go", "_check.go"), text)
    write(root + "/all/all_test.go", "package all\n\nimport (\n\t\"os\"\n\t\"testing\"\n" + "".join(f'\t"leetcode-study/go/alts/{n}"\n' for n in names)
          + ")\n\nfunc TestAll(t *testing.T) {\n" + "".join(f'\trun(t, "{n}", {n}.TestSolution)\n' for n in names)
          + "}\n\nfunc run(t *testing.T, name string, f func(*testing.T)) {\n\tif err := os.Chdir(root + \"/alts/\" + name); err != nil {\n\t\tt.Fatal(err)\n\t}\n\tt.Run(name, f)\n}\n\nconst root = `" + os.path.abspath(root) + "`\n")


def build(tmp):
    """組出 tmp/lc 與 tmp/hr 兩個專案，回傳 (解法數, 標示會超時的資料夾)"""
    n, slow = 0, set()
    src = os.path.join(ROOT, "go")
    for kind in ("lc", "hr"):
        shutil.copytree(os.path.join(src, "internal"), os.path.join(tmp, kind, "internal"))
        write(os.path.join(tmp, kind, "go.mod"), f"module leetcode-study/go\n\ngo {'1.22' if kind == 'lc' else '1.20'}\n")
    hr = os.path.join(tmp, "hr", "internal", "hr", "hr.go")
    text = read(hr)
    for old, new in (("10 * time.Second", "4 * time.Second"), ('"-test.run=^TestSolution$"', '"-test.run=^"+strings.ReplaceAll(t.Name(), "/", "$/^")+"$"')):
        assert old in text, old
        text = text.replace(old, new)
    write(hr, text)
    for pid, items in alts.load("top100").items():
        d = glob.glob(os.path.join(src, "top100", f"p{pid:04d}_*"))[0]
        for k, it in enumerate(items, 1):
            if "code" not in it:
                continue
            dst = os.path.join(tmp, "lc", "alts", f"{os.path.basename(d)}_{k}")
            os.makedirs(dst)
            for f in glob.glob(d + "/*_test.go") + glob.glob(d + "/types.go"):
                shutil.copy(f, dst)
            write(dst + "/solution.go", with_imports(f"p{pid:04d}", it["code"]))
            n += 1

    # 骨架重新產生一份，不用使用者可能已經改過的練習檔
    fresh = os.path.join(tmp, "fresh")
    shutil.copytree(src, fresh + "/go", ignore=shutil.ignore_patterns("practice"))
    for page in ("leetcode-top100.html", "hackerrank-kit.html"):
        shutil.copy(os.path.join(ROOT, page), fresh)
    p = go(["run", "./cmd/genpractice"], fresh + "/go")
    assert p.returncode == 0, p.stderr
    for pid, items in alts.load("hackerrank").items():
        d = glob.glob(os.path.join(fresh, "go", "practice", "hackerrank", f"h{pid:02d}_*"))[0]
        for k, it in enumerate(items, 1):
            if "code" not in it:
                continue
            dst = os.path.join(tmp, "hr", "alts", f"{os.path.basename(d)}_{k}")
            if "超時" in it["verdict"]:
                slow.add(os.path.basename(dst))
            shutil.copytree(d, dst)
            write(dst + "/main.go", fill(read(d, "main.go"), it["code"]))
            n += 1
    for kind in ("lc", "hr"):
        bundle(os.path.join(tmp, kind))
    return n, slow


def report(p, slow, count):
    """回傳失敗的解法數；slow 是標示會超時的那些"""
    status, out, ran = {}, {}, set()
    for line in p.stdout.splitlines():
        e = json.loads(line)
        _, name, case, *_ = (e.get("Test", "") + "///").split("/")
        ran.add(name)
        key = (name or "整體", case)
        if e["Action"] in ("pass", "fail"):
            status[key] = e["Action"]
        out[key] = out.get(key, "") + e.get("Output", "")
    ran.discard("")
    count.extend(ran)
    bad = 0
    for name in {k[0] for k, v in status.items() if v == "fail" and k[0] != "整體"}:
        cases = {t: v for (n, t), v in status.items() if n == name and t}
        if name in slow and "pass" in cases.values() and all(v == "pass" or "還沒結束" in out[name, t] for t, v in cases.items()):
            print("大測資超時（符合標示）：", name, [t for t, v in cases.items() if v == "fail"])
            continue
        bad += 1
        print("失敗：", name, "\n".join(o for (n, _), o in out.items() if n == name)[:1500])
    if p.stderr.strip():
        bad += 1
        print(p.stderr[:3000])
    return bad


def main():
    keep = sys.argv[2] if sys.argv[1:2] == ["-keep"] else None
    with tempfile.TemporaryDirectory() as t:
        tmp = keep or t
        n, slow = build(tmp)
        with ThreadPoolExecutor(2) as ex:
            res = list(ex.map(lambda k: go(["test", "-json", "-timeout", "100s", "./all"], os.path.join(tmp, k)), ("lc", "hr")))
            vet = list(ex.map(lambda k: go(["vet", "./alts/..."], os.path.join(tmp, k)), ("lc", "hr")))
        count = []
        for v in vet:
            if v.returncode:
                print(v.stderr[:3000])
        bad = sum(v.returncode != 0 for v in vet) + sum(report(p, slow, count) for p in res)
        if len(count) != n:  # 編譯失敗時一個都不會跑
            bad += 1
            print(f"應該跑 {n} 個，實際跑了 {len(count)} 個")
        print(f"其他解法 {n} 個，" + ("有錯誤" if bad else "全部通過"))
        return bool(bad)


if __name__ == "__main__":
    sys.exit(main())
