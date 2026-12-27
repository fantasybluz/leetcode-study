package p0048

import "slices"

func rotate(matrix [][]int) {
	// 先沿主對角線轉置
	for i := range matrix {
		for j := i + 1; j < len(matrix); j++ {
			matrix[i][j], matrix[j][i] = matrix[j][i], matrix[i][j]
		}
	}
	// 再把每一列左右反轉
	for _, row := range matrix {
		slices.Reverse(row)
	}
}
