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
	if i.row >= i.rows || i.col >= i.cols || i.row < 0 || i.col < 0 {
		return false
	}

	return true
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
	islands := 0
	rows := len(grid)
	cols := len(grid[0])
	total := rows * cols
	visited := make([]bool, total)

	for row, data := range grid {
		for col, d := range data {
			position := cols*row + col
			if visited[position] {
				continue
			}

			if d == '1' {
				islands += 1
				q := Queue{}
				i := Item{row, col, rows, cols}
				if !visited[i.Position()] && i.Valid() {
					q.Enqueue(Item{row: row, col: col})
				}
				for !q.IsEmpty() {
					item, exists := q.Dequeue()
					if visited[item.Position()] {
						continue
					} else {
						visited[item.Position()] = true
					}

					if exists {
						surroundings := []Item{
							{item.row, item.col + 1, rows, cols},
							{item.row, item.col - 1, rows, cols},
							{item.row + 1, item.col, rows, cols},
							{item.row - 1, item.col, rows, cols},
						}

						for _, sItem := range surroundings {
							if sItem.Valid() && grid[sItem.row][sItem.col] == '1' && !visited[sItem.Position()] {
								q.Enqueue(sItem)
							}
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
