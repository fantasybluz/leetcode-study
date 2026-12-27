// Package lc 放題目共用的節點型別，以及測試用的小工具。
package lc

import (
	"fmt"
	"reflect"
	"sort"
	"testing"
)

// ListNode 與 LeetCode 的單向鏈結串列節點相同。
type ListNode struct {
	Val  int
	Next *ListNode
}

// TreeNode 與 LeetCode 的二元樹節點相同。
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// List 由值建立鏈結串列。
func List(vals ...int) *ListNode {
	dummy := &ListNode{}
	tail := dummy
	for _, v := range vals {
		tail.Next = &ListNode{Val: v}
		tail = tail.Next
	}
	return dummy.Next
}

// Cycle 建立尾端接回第 pos 個節點（從 0 起算）的環狀串列。
func Cycle(pos int, vals ...int) *ListNode {
	head := List(vals...)
	var entry, tail *ListNode
	for i, p := 0, head; p != nil; i, p = i+1, p.Next {
		if i == pos {
			entry = p
		}
		tail = p
	}
	tail.Next = entry
	return head
}

// Vals 把鏈結串列轉成 slice；太長（可能不小心接成環）就停下來。
func Vals(head *ListNode) []int {
	out := []int{}
	for p := head; p != nil && len(out) < 10000; p = p.Next {
		out = append(out, p.Val)
	}
	return out
}

// Tree 依 LeetCode 的層序格式建樹，nil 代表沒有節點。
func Tree(vals ...any) *TreeNode {
	if len(vals) == 0 || vals[0] == nil {
		return nil
	}
	root := &TreeNode{Val: vals[0].(int)}
	q := []*TreeNode{root}
	for i := 1; i < len(vals); {
		cur := q[0]
		q = q[1:]
		for _, side := range []**TreeNode{&cur.Left, &cur.Right} {
			if i < len(vals) {
				if vals[i] != nil {
					*side = &TreeNode{Val: vals[i].(int)}
					q = append(q, *side)
				}
				i++
			}
		}
	}
	return root
}

// Level 把樹轉回層序字串，用來比較結構；節點太多（可能接成環）就停下來。
func Level(root *TreeNode) []string {
	out := []string{}
	q := []*TreeNode{root}
	for len(q) > 0 && len(out) < 10000 {
		cur := q[0]
		q = q[1:]
		if cur == nil {
			out = append(out, "nil")
			continue
		}
		out = append(out, fmt.Sprint(cur.Val))
		q = append(q, cur.Left, cur.Right)
	}
	return out
}

// Inorder 回傳中序走訪結果。
func Inorder(root *TreeNode) []int {
	if root == nil {
		return nil
	}
	return append(append(Inorder(root.Left), root.Val), Inorder(root.Right)...)
}

// Balanced 檢查每個節點左右子樹高度差是否都不超過 1。
func Balanced(root *TreeNode) bool {
	var height func(*TreeNode) int
	height = func(n *TreeNode) int {
		if n == nil {
			return 0
		}
		l, r := height(n.Left), height(n.Right)
		if l < 0 || r < 0 || l-r > 1 || r-l > 1 {
			return -1
		}
		return 1 + max(l, r)
	}
	return height(root) >= 0
}

// Grid 把字串列轉成 [][]byte。
func Grid(rows ...string) [][]byte {
	g := make([][]byte, len(rows))
	for i, r := range rows {
		g[i] = []byte(r)
	}
	return g
}

// Mut 執行會原地修改 v 的函式，再回傳 v。
func Mut[T any](v T, f func(T)) T {
	f(v)
	return v
}

// Eq 比較結果；nil slice 和空 slice 視為相同。
func Eq[T any](t *testing.T, name string, got, want T) {
	t.Helper()
	g, w := reflect.ValueOf(got), reflect.ValueOf(want)
	if g.Kind() == reflect.Slice && g.Len() == 0 && w.Len() == 0 {
		return
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s：得到 %v，預期 %v", name, got, want)
	}
}

// EqAnyOrder 比較結果，外層順序不限。
func EqAnyOrder[T any](t *testing.T, name string, got, want []T) {
	t.Helper()
	if !reflect.DeepEqual(keys(got, false), keys(want, false)) {
		t.Errorf("%s：得到 %v，預期 %v（順序不限）", name, got, want)
	}
}

// EqSet 比較結果，外層與內層順序都不限。
func EqSet[T any](t *testing.T, name string, got, want [][]T) {
	t.Helper()
	if !reflect.DeepEqual(keys(got, true), keys(want, true)) {
		t.Errorf("%s：得到 %v，預期 %v（順序不限）", name, got, want)
	}
}

func keys[T any](items []T, inner bool) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		if v := reflect.ValueOf(it); inner {
			parts := make([]string, v.Len())
			for i := range parts {
				parts[i] = fmt.Sprintf("%#v", v.Index(i).Interface())
			}
			sort.Strings(parts)
			out = append(out, fmt.Sprintf("%q", parts))
		} else {
			out = append(out, fmt.Sprintf("%#v", it))
		}
	}
	sort.Strings(out)
	return out
}
