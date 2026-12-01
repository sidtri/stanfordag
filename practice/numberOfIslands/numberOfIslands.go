package main

import "fmt"

type Item struct {
	row  int
	col  int
	rows int
	cols int
}

func (i Item) Position() int {
	return i.cols*i.row + i.col
}

func (i Item) Valid() bool {
	return i.row >= 0 && i.row < i.rows && i.col >= 0 && i.col < i.cols
}

type Queue []Item

func (q *Queue) Enqueue(item Item) {
	*q = append(*q, item)
}

func (q *Queue) Dequeue() (Item, bool) {
	if len(*q) == 0 {
		return Item{}, false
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

	rows := len(grid)
	cols := len(grid[0])
	visited := make([]bool, rows*cols)
	islands := 0

	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			start := Item{row: row, col: col, rows: rows, cols: cols}
			if grid[row][col] != '1' || visited[start.Position()] {
				continue
			}

			islands++
			q := Queue{}
			visited[start.Position()] = true
			q.Enqueue(start)

			for !q.IsEmpty() {
				item, _ := q.Dequeue()

				surroundings := []Item{
					{item.row, item.col + 1, rows, cols},
					{item.row, item.col - 1, rows, cols},
					{item.row + 1, item.col, rows, cols},
					{item.row - 1, item.col, rows, cols},
				}

				for _, sItem := range surroundings {
					if !sItem.Valid() {
						continue
					}
					if grid[sItem.row][sItem.col] != '1' {
						continue
					}
					if visited[sItem.Position()] {
						continue
					}
					visited[sItem.Position()] = true
					q.Enqueue(sItem)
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
