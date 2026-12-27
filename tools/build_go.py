#!/usr/bin/env python3
"""把 Go 內容放進網頁，並把模板程式碼帶進圖解演算法頁。可以重複執行：每次先清掉上一次放進去的內容再重放。

來源：
  go/top100、go/hackerrank      推薦的解答（有測試）
  tools/content/alts-*.txt      其他解法（由 check_alts.py 測試）
  tools/content/handbook.html   語法手冊的 Go 章節
  tools/content/drills*.txt     語法練習本的 Go 答案、Go 專屬題
  tools/content/cheat.txt       速查表的 Go 欄

只處理 <!--go-->…<!--/go--> 之間的內容、data-tags-go、data-title-go 屬性與表格的 colg 欄。
"""
import glob
import html
import os
import re

import alts

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
CONTENT = os.path.join(ROOT, "tools", "content")
HB = "leetcode-handbook.html"

PKGS = {
    "bufio": "bufio", "cmp": "cmp", "heap": "container/heap", "fmt": "fmt", "math": "math", "bits": "math/bits",
    "list": "container/list", "os": "os", "rand": "math/rand", "slices": "slices", "sort": "sort", "strconv": "strconv", "strings": "strings",
}

NODE = """type node struct {
	val         int
	left, right *node
}

func insert(root *node, v int) *node {
	if root == nil {
		return &node{val: v}
	}
	if v < root.val {
		root.left = insert(root.left, v)
	} else {
		root.right = insert(root.right, v)
	}
	return root
}

"""

# (標籤, 判斷用的正規表示式, 什麼時候用, 手冊章節)
MAP_KEY = r"map\[(?:[^\[\]]|\[\d*\])+\]"
TAGS = [
    ("slice 切片", r"(?<![\]\w])\[\](?!\[)[*\w]", "長度會變或固定的序列都用它，append 加到尾端", 5),
    ("二維 slice", r"\[\]\[\]", "網格、矩陣、DP 表格、鄰接串列", 5),
    ("固定長度陣列", r"(?<!map)(?<![\w\])])\[\d+\](?:\[\d+\])?\w", "字母計數 [26]int、座標 [2]int；可以比較、可以當 map 的 key", 5),
    ("map 雜湊表", MAP_KEY + r"(?!bool\b|struct\{\})[\[\]*\w]", "key → value 的 O(1) 查詢、計數、分組", 8),
    ("map 當集合", MAP_KEY + r"(?:bool\b|struct\{\})", "Go 沒有 set，用 map 判斷有沒有出現過", 8),
    ("string 字串", r"\bstring\b", "不可修改的字串，s[i] 是 byte", 4),
    ("[]byte 可修改字串", r"\[\]byte", "要逐字修改、反轉或組合字串時", 4),
    ("strings.Builder", r"strings\.Builder", "大量串接字串", 4),
    ("字元轉數字 c - 'a'", r"- ?'[a0A]'", "把字母轉成 0～25 的索引，或把數字字元轉成整數", 4),
    ("slice 當堆疊", r"([\w.]+) = \1\[:len\(\1\)-1\]", "後進先出：括號配對、單調堆疊、回溯的路徑", 10),
    ("slice 當佇列", r"([\w.]+) = \1\[1:\]", "先進先出：BFS、滑動視窗的單調佇列", 10),
    ("container/heap 堆積", r"\bheap\.\w", "反覆取出目前最小或最大值、前 K 大、合併多個有序序列", 11),
    ("排序 sort／slices", r"sort\.(?:Slice|SliceStable|Ints|Strings|Sort)\b|slices\.Sort", "先排序再處理，例如合併區間、雙指標", 5),
    ("二分搜尋 sort.Search", r"sort\.Search|slices\.BinarySearch", "在已排序資料或單調條件中找第一個成立的位置", 12),
    ("多重指派交換", r"(?m)([^\s,]+), ([^\s,]+) = \2, \1(?![\w\[.])", "一行交換兩個值，不用暫存變數", 5),
    ("閉包遞迴 var dfs func", r"var \w+ func\(", "遞迴要共用外部變數時；要先宣告再指派", 13),
    ("ListNode 鏈結串列", r"\bListNode\b", "以指標串起來的節點，操作 Next", 14),
    ("TreeNode 二元樹", r"\bTreeNode\b", "每個節點有左右子節點，通常用遞迴處理", 14),
    ("Node 隨機指標節點", r"\.Random\b", "第 138 題專用的節點，多一個 Random 指標", 14),
    ("自訂 struct", r"(?m)^\s*type \w+ struct", "把多個欄位包在一起，例如節點、座標、堆積元素", 6),
    ("math.MaxInt／MinInt", r"math\.(?:Max|Min)Int", "當作初始的無限大或無限小", 2),
    ("位元運算", r"\bbits\.|\^|(?<!&)&\s?1\b|\|=|1 ?<< ?\w", "XOR 抵消、計算位元數、位元遮罩", 15),
]


def read(*p):
    with open(os.path.join(*p), encoding="utf-8") as f:
        return f.read()


def mark(s):
    return "<!--go-->" + s + "<!--/go-->"


def clean(t):
    t = re.sub(r"<!--go-->.*?<!--/go-->", "", t, flags=re.S)
    return re.sub(r' data-(?:tags|title|names)-go="[^"]*"', "", t)


def strip_comments(code):
    return re.sub(r"//[^\n]*", "", code)


def script(code, wrap=""):
    assert "</script" not in code
    attr = f' data-wrap="{wrap}"' if wrap else ""
    return f'<script type="text/plain" class="go"{attr}>\n{code.strip(chr(10))}\n</script>'


def tags_of(code):
    code = strip_comments(code)
    # 讀輸入、印輸出的外框不算解法用到的語法
    core = re.sub(r"(?ms)^func (?:main|readInts|printInts)\(.*?^}\n", "", code)
    res = [t for t in TAGS if re.search(t[1], core)]
    names = [m.group(1) for m in re.finditer(r"(?m)^func (?:\([^)]*\) )?(\w+)\(", core)]
    for m in re.finditer(r"(?ms)^func (?:\([^)]*\) )?(\w+)\((.*?)^}", core):
        if m.group(1) in names and re.search(r"(?<!\w)" + m.group(1) + r"\(", m.group(2).split("{\n", 1)[-1]):
            res.append(("遞迴", "", "函式呼叫自己：樹、回溯、分治、記憶化搜尋", 13))
            break
    return res or [("只用基本變數", "", "只需要幾個 int 變數滾動更新，不需要容器", 2)]


def tag_html(tags):
    out = '<div class="tags L go"><span class="tl">語法</span>'
    for name, _, when, sec in tags:
        n = html.escape(name)
        out += (f'<span class="tg" role="button" tabindex="0" data-tag="{n}" title="什麼時候用：{html.escape(when)}(點一下篩選用到它的題目)">'
                f'{n} <a class="hb" href="{HB}#s{sec}" title="看語法手冊對應章節">手冊</a></span>')
    return out + "</div>"


GUIDE = [
    "map[K]V", "map[T]bool", "排序 + sort.SearchInts（沒有 TreeMap）", "有序 slice + slices.Insert", "container/heap",
    "slice（append / st[:len(st)-1]）", "slice（append / q[1:]）", "slice（兩端切片）", "make([]int, n)", "slice + append",
    "[][]int", "[2]int 或 struct", "[26]int", "strings.Builder 或 []byte", "int（本來就是 64 位元）", "遞迴函式或 var dfs func",
]


def guide(t):
    i = t.index('<table class="guide">')
    j = t.index("</table>", i)
    tb = t[i:j].replace("<th>Java</th>", "<th>Java</th>" + mark("<th>Go</th>"), 1)
    cells = iter(GUIDE)
    tb, n = re.subn(r'(<td class="colj">.*?</td>)', lambda m: m.group(1) + mark(f'<td class="colg"><code>{html.escape(next(cells))}</code></td>'), tb)
    assert n == len(GUIDE), n
    return t[:i] + tb + t[j:]


def solutions(items, code, cx, whole):
    """Go 的解答區：由簡單到推薦排列，每個解法各自收合。code 是推薦的解答，whole 表示它是含 main 的完整程式"""
    esc = lambda x: html.escape(x, quote=False)
    if len(items) == 1:
        return f'\n<p class="altnote"><b>{esc(items[0]["name"])}</b>　{esc(items[0]["why"])}</p>{script(code)}\n'
    out = f'\n<p class="altnote">{len(items)} 種解法，從簡單開始排。先自己想，再一個一個打開看為什麼要改進。</p>\n'
    after = False
    for k, it in enumerate(items, 1):
        best = "code" not in it
        star = '<span class="best">推薦</span>' if best else '<span class="more">補充</span>' if after else ""
        after = after or best
        cost = cx if best else f'時間 <code>{esc(it["time"])}</code>　空間 <code>{esc(it["space"])}</code>'
        body = f'<p>{esc(it["why"])}</p>\n'
        if best:
            body += script(code)
        else:
            src = alts.with_helpers(it["code"]) if whole else it["code"]
            body += f'<p class="cx">送出後：{esc(it["verdict"])}</p>\n' + script(src).replace('class="go"', 'class="go" data-alt="1"')
            if whole:
                pk = "、".join(f"<code>{p}</code>" for p in imports_of(src))
                body += '\n<p class="note">只要換掉這部分，讀輸入和 main 照用推薦解法的' + (f"；會用到的 import：{pk}" if pk else "") + "。</p>"
        out += f'<details class="alt"><summary>解法 {k}　{esc(it["name"])}{star}<span class="cost">{cost}</span></summary>\n{body}\n</details>\n'
    return out


def problems(page, folder, file, prefix):
    t = clean(read(ROOT, page))
    srcs = {}
    for d in glob.glob(os.path.join(ROOT, "go", folder, prefix + "*")):
        code = read(d, file)
        if folder == "top100":  # LeetCode 只貼函式，不要 package
            code = re.sub(r"\Apackage \w+\n+", "", code)
        srcs[int(re.search(r"\d+", os.path.basename(d)).group())] = code
    used = set()
    more = alts.load(folder)
    assert set(more) == set(srcs), set(more) ^ set(srcs)

    def one(m):
        a = m.group(0)
        pid = int(re.search(r'data-id="(\d+)"', a).group(1))
        used.add(pid)
        code = srcs[pid]
        tags = tags_of(code)
        attr = html.escape("|".join(x[0] for x in tags))
        names = html.escape("|".join(x["name"] for x in more[pid]).lower())  # 讓搜尋也找得到其他解法
        a = re.sub(r'( data-tags-java="[^"]*")', lambda k: k.group(1) + f' data-tags-go="{attr}" data-names-go="{names}"', a, count=1)
        a = re.sub(r'(<div class="tags L java">.*?</div>)', lambda k: k.group(1) + mark(tag_html(tags)), a, count=1, flags=re.S)
        cx = re.search(r'<p class="cx">(時間 .*?)</p>', a).group(1)
        a, n = re.subn(r'(<div class="L java"><script.*?</script></div>)', lambda k: k.group(1) + mark('\n<div class="L go">' + solutions(more[pid], code, cx, folder == "hackerrank") + "</div>"), a, flags=re.S)
        assert n == 1, (pid, n)
        return a

    t = re.sub(r'<article class="prob".*?</article>', one, t, flags=re.S)
    assert used == set(srcs), used ^ set(srcs)
    return page, guide(t)


def blocks(name):
    for b in re.split(r"^=== ", read(CONTENT, name), flags=re.M)[1:]:
        head, body = b.split("\n", 1)
        yield [x.strip() for x in re.split(r" \|(?: |$)", head)], body.replace("@BST\n", NODE)


def load_drills():
    """回傳 (原有題目的 Go 答案, Go 專屬題)"""
    ans = {h[0]: {"hint": h[1], "code": c} for h, c in blocks("drills.txt")}
    only = []
    for h, c in blocks("drills-go-only.txt"):
        code, exp = c.split("=> ", 1)
        only.append({"id": h[0], "level": int(h[1]), "q": h[2], "hint": h[3], "code": code, "exp": exp.rstrip("\n")})
    return ans, only


def imports_of(code):
    code = strip_comments(code)
    return [p for k, p in PKGS.items() if re.search(r"(?<![\w.])" + k + r"\.\w", code)]


def answer(code):
    where = "已經包含 <code>main</code>，前面補上 <code>package main</code>" if "func main()" in code else "放在 <code>func main() { }</code> 裡面執行"
    pk = "、".join(f"<code>{p}</code>" for p in imports_of(code))
    return f'\n<div class="L go">{script(code)}<p class="note">{where}；需要的 import：{pk}。</p></div>'


def drills():
    page = "syntax-drills.html"
    t = clean(read(ROOT, page))
    ans, only = load_drills()
    used = set()

    def one(m):
        a = m.group(0)
        did = re.search(r'data-id="([^"]+)"', a).group(1)
        used.add(did)
        g = ans[did]
        if g["hint"]:
            a = re.sub(r"(<details><summary>提示</summary>.*?)(</details>)", lambda k: k.group(1) + mark(f'<p class="L go"><b>Go</b>：{g["hint"]}</p>') + k.group(2), a, count=1, flags=re.S)
        a, n = re.subn(r"\n</details></article>$", lambda k: mark(answer(g["code"])) + k.group(0), a)
        assert n == 1, did
        return a

    t = re.sub(r'<article class="prob drill".*?</article>', one, t, flags=re.S)
    assert used == set(ans), used ^ set(ans)

    sec = '<section class="cat L go" id="tgo" data-title="★ Go 專屬：必熟語法"><h2>★ Go 專屬：必熟語法 <span class="cnt"></span></h2>\n'
    sec += f'<p class="lead">這 {len(only)} 題只針對 Go 和別的語言不一樣、又最常寫錯的地方。對應<a href="{HB}#gofluent" style="color:var(--accent)">手冊的必熟語法清單</a>，建議練到不看提示就能寫出來。</p>\n'
    for d in only:
        i = d["id"]
        sec += (f'<article class="prob drill" data-id="{i}">\n<header><label class="solved" title="標記為練過"><input type="checkbox" data-solved="{i}" aria-label="標記 {i} 為練過"></label>\n'
                f'<span class="num">{i}</span><h3>{d["q"]}</h3><span class="lv" title="難度">{"★" * d["level"]}{"☆" * (3 - d["level"])}</span></header>\n'
                f'<div class="exp"><span>預期輸出</span><pre>{html.escape(d["exp"])}</pre></div>\n<details><summary>提示</summary><p>{d["hint"]}</p></details>\n'
                f'<details class="sol"><summary>參考答案</summary>{answer(d["code"])}\n</details></article>\n')
    t = t.replace('<section class="cat" id="t2"', mark(sec + "</section>\n") + '<section class="cat" id="t2"', 1)

    # 速查表
    rows = [re.split(r" \| ", l) for l in read(CONTENT, "cheat.txt").splitlines() if l.strip()]
    i = t.index('<table class="cheat">')
    j = t.index("</table>", i)
    tb = t[i:j].replace("<th>Java</th>", "<th>Java</th>" + mark("<th>Go</th>"), 1)
    it = iter(rows)

    def row(m):
        r = next(it)
        assert html.unescape(m.group(1)) == r[0], (m.group(1), r[0])
        note = m.group(4)
        if len(r) > 2:
            note += mark(("；" if note else "") + "Go：" + r[2])
        return f"<tr><td>{m.group(1)}</td><td>{m.group(2)}</td><td>{m.group(3)}</td>{mark('<td><code>' + html.escape(r[1]) + '</code></td>')}<td>{note}</td></tr>"

    tb, n = re.subn(r"<tr><td>(.*?)</td><td>(.*?)</td><td>(.*?)</td><td>(.*?)</td></tr>", row, tb)
    assert n == len(rows), (n, len(rows))
    return page, t[:i] + tb + t[j:]


def handbook():
    t = clean(read(ROOT, HB))
    n = 0
    for b in re.split(r"^@@ ", read(CONTENT, "handbook.html"), flags=re.M)[1:]:
        head, body = b.split("\n", 1)
        sid, title = [x.strip() for x in head.split(" | ")]
        body = body.strip("\n")
        if sid == "gofluent":  # 只有 Go 才有的章節，放在第 0 章後面
            sec = (f'<section class="L go" id="gofluent" data-title="{title}">\n{body}\n'
                   '<div class="done-row"><label><input type="checkbox" data-done="gofluent">讀完了</label></div>\n</section>\n\n')
            k = t.index('<section id="s1"')
            t = t[:k] + mark(sec) + t[k:]
            continue
        i = t.index(f'<section id="{sid}"')
        j = t.index('<div class="done-row">', i)
        t = t[:j] + mark(f'<div class="L go">\n{body}\n</div>\n') + t[j:]
        t = re.sub(rf'(<section id="{sid}"[^>]*?)>', lambda m: m.group(1) + f' data-title-go="{html.escape(title)}">', t, count=1)
        n += 1
    assert n == 19, n
    return HB, t


def visual(hb, top):
    """圖解頁的模板程式碼：<!--code:來源--> 的來源是手冊小節 16.x、手冊第 11 章 h11、熱題 100 的 pNNN（只取推薦解法，其他解法有 data-alt），或 merge"""
    page = "algorithm-visual.html"
    codes = {}

    def put(key, lang, code):
        codes.setdefault(key, {}).setdefault(lang, []).append(code.strip("\n"))

    token = r'<h3>([\d.]*).*?</h3>|<script type="text/plain" class="(\w+)"[^>]*>(.*?)</script>'
    for sid, end in (("s16", "s17"), ("s11", "s12")):
        cur = "h11" if sid == "s11" else ""
        for h, lang, code in re.findall(token, hb[hb.index(f'<section id="{sid}"'):hb.index(f'<section id="{end}"')], re.S):
            if not lang:
                cur = h or cur
            else:
                put(cur, lang, code)
    for pid, art in re.findall(r'<article class="prob" id="(p\d+)"(.*?)</article>', top, re.S):
        for lang, code in re.findall(r'<script type="text/plain" class="(\w+)">(.*?)</script>', art, re.S):
            put(pid, lang, code)
    for b in re.split(r"^=== ", read(CONTENT, "mergesort.txt"), flags=re.M)[1:]:
        put("merge", *b.split("\n", 1))

    def one(m):
        key, _, word = m.group(1).partition(":")  # 16.7:lcs＝只取含有 lcs 的那一段
        out = ""
        for lang in ("cpp", "java", "go"):
            cs = codes[key][lang]
            if word:
                # 同一個區塊可能放了好幾個函式（以空行分隔），只留有關的
                parts = [p for c in cs for p in re.split(r"\n\n(?=//)", c)]
                cs = [p for p in parts if word in p.lower()]
            assert cs, (key, lang)
            body = cs[0] if key == "h11" else "\n\n".join(cs)
            out += f'<div class="L {lang}"><script type="text/plain" class="{lang}">\n{body}\n</script></div>\n'
        return f"<!--code:{m.group(1)}-->\n{out}<!--/code-->"

    return page, re.sub(r"<!--code:([\w.:]+)-->.*?<!--/code-->", one, read(ROOT, page), flags=re.S)


if __name__ == "__main__":
    # 全部算完、確認沒有錯誤才寫檔
    pages = [problems("leetcode-top100.html", "top100", "solution.go", "p"), problems("hackerrank-kit.html", "hackerrank", "main.go", "h"), drills(), handbook()]
    pages.append(visual(pages[3][1], pages[0][1]))
    for name, text in pages:
        with open(os.path.join(ROOT, name), "w", encoding="utf-8") as f:
            f.write(text)
        print(name, "ok")
