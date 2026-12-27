"""讀取 tools/content/alts-*.txt：每一題由簡單到推薦的多種 Go 解法。

=== 題號
- 名稱 | 時間 | 空間 | 送出結果      其他解法，下面接說明與 ``` 包住的程式碼
* 名稱 | 為什麼推薦                  go/ 資料夾裡的解答（程式碼不寫在這裡）
"""
import glob
import os
import re

CONTENT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "content")
HELPERS = {
    "max": "func max(a, b int) int {\n\tif a > b {\n\t\treturn a\n\t}\n\treturn b\n}\n",
    "min": "func min(a, b int) int {\n\tif a < b {\n\t\treturn a\n\t}\n\treturn b\n}\n",
}


def load(kind):
    """回傳 {題號: [解法]}，解法是 dict；推薦的那個沒有 code"""
    res = {}
    for path in sorted(glob.glob(os.path.join(CONTENT, f"alts-{kind}*.txt"))):
        with open(path, encoding="utf-8") as f:
            text = f.read()
        for b in re.split(r"^=== ", text, flags=re.M)[1:]:
            pid, body = b.split("\n", 1)
            pid = int(pid)
            assert pid not in res, (kind, pid)
            items = list(parse(body))
            assert sum("code" not in x for x in items) == 1, (kind, pid)
            res[pid] = items
    return res


def parse(body):
    lines = iter(body.split("\n"))
    for line in lines:
        if not line.strip():
            continue
        f = [x.strip().replace("\\|", "|") for x in re.split(r"(?<!\\) \| ", line[2:])]
        if line.startswith("* "):
            assert len(f) == 2, line
            yield {"name": f[0], "why": f[1]}
            continue
        assert line.startswith("- ") and len(f) == 4, line
        why = next(lines)
        assert next(lines) == "```", line
        code = []
        while (x := next(lines)) != "```":
            code.append(x)
        yield {"name": f[0], "time": f[1], "space": f[2], "verdict": f[3], "why": why, "code": "\n".join(code) + "\n"}


def with_helpers(code):
    """HackerRank 的 Go 版本較舊，沒有內建的 max／min，用到就補上"""
    for name, src in HELPERS.items():
        if re.search(rf"(?<![\w.]){name}\(", code) and f"func {name}(" not in code:
            code += "\n" + src
    return code
