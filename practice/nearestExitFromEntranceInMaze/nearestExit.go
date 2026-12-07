package main

import "fmt"

type Item struct {
	row       int
	col       int
	pathCount int
	entrance  bool
}
type Queue struct {
	items []Item
}

func (q *Queue) Enqueue(item Item) {
	q.items = append(q.items, item)
}

func (q *Queue) Dequeue() (Item, bool) {
	if len(q.items) == 0 {
		return Item{}, false
	}
	item := q.items[0]
	q.items = q.items[1:]
	return item, true
}

func (q *Queue) IsEmpty() bool {
	return len(q.items) == 0
}

func nearestExit(maze [][]byte, entrance []int) int {
	q := Queue{}
	rowLength := len(maze)
	colLength := 0
	isBorder := func(item Item) bool {
		if item.row == 0 || item.col == 0 {
			return true
		}
		if item.row == rowLength-1 {
			return true
		}
		if item.col == colLength-1 {
			return true
		}

		return false
	}

	if rowLength > 0 {
		colLength = len(maze[0])
	}
	output := -1
	visited := make([]bool, rowLength*colLength)
	q.Enqueue(Item{row: entrance[0], col: entrance[1], entrance: true})

	for !q.IsEmpty() {
		item, _ := q.Dequeue()
		if isBorder(item) && !item.entrance {
			return item.pathCount
		}

		index := (item.row * colLength) + item.col
		if visited[index] {
			continue
		}

		visited[index] = true

		pathCount := item.pathCount + 1
		row := item.row + 1
		if row < rowLength {
			newItem := Item{row: row, col: item.col, pathCount: pathCount}
			val := maze[row][item.col]
			if val == '.' {
				q.Enqueue(newItem)
			}
		}

		row = (item.row - 1)
		if row >= 0 {
			newItem := Item{row: row, col: item.col, pathCount: pathCount}
			val := maze[row][item.col]
			if val == '.' {
				q.Enqueue(newItem)
			}
		}

		col := item.col + 1
		if col < colLength {
			newItem := Item{row: item.row, col: col, pathCount: pathCount}
			val := maze[item.row][col]
			if val == '.' {
				q.Enqueue(newItem)
			}
		}

		col = item.col - 1
		if col >= 0 {
			newItem := Item{row: item.row, col: col, pathCount: pathCount}
			val := maze[item.row][col]
			if val == '.' {
				q.Enqueue(newItem)
			}
		}
	}

	return output
}

func main() {
	// fmt.Println("Output", nearestExit([][]byte{{'+', '+', '.', '+'}, {'.', '.', '.', '+'}, {'+', '+', '+', '.'}}, []int{1, 2}))
	fmt.Println("output", nearestExit([][]byte{{'.', '+', '+', '+', '+'}, {'.', '+', '.', '.', '.'}, {'.', '+', '.', '+', '.'}, {'.', '.', '.', '+', '.'}, {'+', '+', '+', '+', '.'}}, []int{0, 0}))
}
