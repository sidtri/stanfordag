package main

import "fmt"

type Cell struct {
	row int
	col int
}

func (i Cell) Neighbours() [4]Cell {
	return [4]Cell{
		{i.row, i.col + 1},
		{i.row, i.col - 1},
		{i.row + 1, i.col},
		{i.row - 1, i.col},
	}
}

type Queue []Cell

func (q *Queue) Enqueue(item Cell) {
	*q = append(*q, item)
}

func (q *Queue) Dequeue() (Cell, bool) {
	if len(*q) == 0 {
		return Cell{}, false
	}
	item := (*q)[0]
	// (*q)[0] = 0
	*q = (*q)[1:]
	return item, true
}

func (q *Queue) IsEmpty() bool {
	return len(*q) == 0
}

func numIslands(grid [][]byte) int {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0
	}

	islands := 0
	rows := len(grid)
	cols := len(grid[0])
	visited := make([][]bool, rows)
	for i := range visited {
		visited[i] = make([]bool, cols)
	}
	inBound := func(cell Cell) bool {
		return cell.row < rows && cell.col < cols && cell.row >= 0 && cell.col >= 0
	}

	for row, data := range grid {
		for col, d := range data {
			if visited[row][col] {
				continue
			}

			if d == '1' {
				q := Queue{}
				i := Cell{row, col}
				if !visited[row][col] && inBound(i) {
					q.Enqueue(i)
					visited[row][col] = true
					islands += 1
				}
				for !q.IsEmpty() {
					item, _ := q.Dequeue()

					for _, sCell := range item.Neighbours() {
						if inBound(sCell) && !visited[sCell.row][sCell.col] && grid[sCell.row][sCell.col] == '1' {
							q.Enqueue(sCell)
							visited[sCell.row][sCell.col] = true
						}
					}
				}
			}
		}
	}

	return islands
}

func main() {
	// 	grid := [][]byte{
	// 		{'1', '1', '1', '1', '0'},
	// 		{'1', '1', '0', '1', '0'},
	// 		{'1', '1', '0', '0', '0'},
	// 		{'0', '0', '0', '0', '0'},
	// 	}
	grid := [][]byte{{'1'}, {'1'}}

	fmt.Println("Output", numIslands(grid))
}
