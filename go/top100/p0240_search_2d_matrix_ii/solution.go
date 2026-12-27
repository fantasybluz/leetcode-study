package p0240

func searchMatrix(matrix [][]int, target int) bool {
	i, j := 0, len(matrix[0])-1 // 從右上角出發
	for i < len(matrix) && j >= 0 {
		if matrix[i][j] == target {
			return true
		}
		if matrix[i][j] > target {
			j-- // 這一行往下都更大，整行排除
		} else {
			i++ // 這一列往左都更小，整列排除
		}
	}
	return false
}
