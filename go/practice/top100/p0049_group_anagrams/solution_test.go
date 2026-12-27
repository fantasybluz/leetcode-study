package p0049

import (
	"testing"

	"leetcode-study/go/internal/lc"
)

func TestSolution(t *testing.T) {
	lc.EqSet(t, "範例", groupAnagrams([]string{"eat", "tea", "tan", "ate", "nat", "bat"}), [][]string{{"bat"}, {"tan", "nat"}, {"eat", "tea", "ate"}})
	lc.EqSet(t, "空字串", groupAnagrams([]string{""}), [][]string{{""}})
	lc.EqSet(t, "次數不同", groupAnagrams([]string{"aab", "abb", "bab"}), [][]string{{"aab"}, {"abb", "bab"}})
}
