package main

import "fmt"

func numEnclaves(grid [][]int) int {
	enclaves := 0
	gridLen := len(grid)
	if gridLen == 0 {
		return 0
	}
	colLen := len(grid[0])

	visited := make([][]bool, gridLen)
	for r := range visited {
		visited[r] = make([]bool, colLen)
	}

	isBoundary := func(r int, c int) bool {
		if r != 0 && c != 0 && r != (gridLen-1) && c != (colLen-1) {
			return false
		}

		return true
	}

	var traverse func(int, int, bool, int) (bool, int)
	traverse = func(r int, c int, touchBoundary bool, num int) (bool, int) {
		if r < 0 || r >= gridLen || c < 0 || c >= colLen {
			return touchBoundary, num
		}
		val := grid[r][c]
		if val == 0 {
			return touchBoundary, num
		}
		if visited[r][c] {
			return touchBoundary, num
		}
		visited[r][c] = true
		if isBoundary(r, c) {
			touchBoundary = true
		}

		num += 1

		boundaries := [][]int{{r + 1, c}, {r - 1, c}, {r, c + 1}, {r, c - 1}}
		for _, b := range boundaries {
			touchBoundary, num = traverse(b[0], b[1], touchBoundary, num)
		}

		return touchBoundary, num
	}

	for r := range grid {
		for c, gg := range grid[r] {
			if gg == 0 {
				continue
			}

			if !visited[r][c] {
				tb, n := traverse(r, c, false, 0)

				if r != 0 && c != 0 && r != (gridLen-1) && c != (colLen-1) {
					if !tb {
						enclaves += n
					}
				}
			}
		}
	}

	return enclaves
}

func main() {
	fmt.Println("output", numEnclaves([][]int{{0, 0, 0, 0}, {1, 0, 1, 0}, {0, 1, 1, 0}, {0, 0, 0, 0}}))
}
