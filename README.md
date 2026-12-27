# 刷題學習地圖(C++ / Java / Go)

自學 LeetCode／HackerRank 用的靜態網頁，每頁都可一鍵切換 C++ / Java / Go。

線上版：https://fantasybluz.github.io/leetcode-study/

| 頁面 | 內容 |
|---|---|
| [新手路線](beginner-path.html) | 四週計畫：每天要讀的章節、圖解與題目，共 26 題，由簡單到中等 |
| [刷題語法手冊](leetcode-handbook.html) | 20 章：型別、輸入輸出、STL／集合框架、題型模板、常見地雷；選 Go 時多一章「Go 必熟語法」 |
| [語法練習本](syntax-drills.html) | 56 題語法小練習＋C++ ⇄ Java ⇄ Go 速查表；選 Go 時多 12 題 Go 專屬題 |
| [圖解演算法](algorithm-visual.html) | 17 個演算法逐步播放：Two Pointers(雙指標)、Binary Search(二分搜尋)、BFS(廣度優先搜尋)、Backtracking(回溯)…，附三語言模板 |
| [LeetCode 熱題 100 解析](leetcode-top100.html) | 17 類 100 題：思路、複雜度、易錯點、三語言解答；Go 版附多種解法 |
| [HackerRank 面試準備 69 題](hackerrank-kit.html) | Interview Preparation Kit 14 主題：輸入輸出格式、完整程式；Go 版附多種解法 |

單檔 HTML、不連外部 CDN,直接用瀏覽器開也能用。進度存在瀏覽器 localStorage。
C++ 範例用 g++ (C++17)、Java 用 javac (JDK 21)、Go 用 Go 1.22 以上編譯，並實際執行驗證過。
題目版權屬 LeetCode／HackerRank;頁面中的題目大意與解答為自行撰寫。

## 用 Go 練習

需要 Go 1.22 以上。`go/practice/` 有 169 題的骨架：函式簽名和測試都寫好了，只要把 `panic("TODO…")` 換成自己的解法。

```sh
cd go
# 1. 打開 practice/top100/p0001_two_sum/solution.go，寫你的解法
# 2. 跑這一題的測試
go test ./practice/top100/p0001_two_sum
go test ./practice/hackerrank/h01_sales_by_match
```

資料夾名稱就是題號（LeetCode 是 `pNNNN`，HackerRank 是頁面上的 `hNN`）。想重寫某一題，把它還原成空白骨架（**會丟掉你寫的內容**）：

```sh
go run ./cmd/genpractice -reset p0001_two_sum
```

## 維護 Go 內容

網頁上的 Go 內容由腳本產生，不要直接改 HTML 裡 `<!--go-->…<!--/go-->` 之間的部分。

| 來源 | 對應頁面 |
|---|---|
| `go/top100/`、`go/hackerrank/` | 熱題 100、HackerRank 的推薦解答 |
| `tools/content/alts-*.txt` | 每題的其他 Go 解法，由簡單到推薦排列（`*` 是推薦的，程式碼在 `go/`） |
| `tools/content/handbook.html` | 語法手冊的 Go 章節 |
| `tools/content/drills.txt`、`drills-go-only.txt`、`cheat.txt` | 語法練習本的答案、Go 專屬題、速查表 |
| `tools/content/mergesort.txt` | 圖解頁的合併排序程式碼（三語言） |

```sh
(cd go && go test ./top100/... ./hackerrank/...)   # 測試解答；practice 沒寫完前本來就會失敗
python3 tools/check_alts.py                        # 每個其他解法都跑同一套測試，在暫存資料夾進行
python3 tools/check_go.py                          # 執行手冊與練習本的每段 Go，核對輸出
python3 tools/build_go.py                          # 重新放進網頁，可重複執行；圖解頁的模板程式碼也由它從手冊與熱題 100 帶入
(cd go && go run ./cmd/genpractice)                # 新增題目後補骨架，不會覆寫已存在的練習檔
```
