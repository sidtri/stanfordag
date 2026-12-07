package main

import "fmt"

type Cell struct {
	row       int
	col       int
	pathCount int
}

func (c Cell) Boundaries() [4]Cell {
	return [4]Cell{
		{c.row, c.col + 1, c.pathCount},
		{c.row, c.col - 1, c.pathCount},
		{c.row + 1, c.col, c.pathCount},
		{c.row - 1, c.col, c.pathCount},
	}
}

type Queue []Cell

func (q *Queue) Enqueue(c Cell) {
	(*q) = append(*q, c)
}

func (q *Queue) Dequeue() (Cell, bool) {
	if len(*q) == 0 {
		return Cell{}, false
	}
	o := (*q)[0]
	*q = (*q)[1:]
	return o, true
}

func (q *Queue) IsEmpty() bool {
	return len(*q) == 0
}

func shortestBridge(grid [][]int) int {
	// identify first island
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0
	}
	rows := len(grid)
	cols := len(grid[0])
	visited := make([][]bool, rows)
	for i := range visited {
		visited[i] = make([]bool, cols)
	}
	inbound := func(c Cell) bool {
		return c.row < rows && c.col < cols && c.row >= 0 && c.col >= 0
	}
	queueTwo := Queue{}

FirstIter:
	for row := range rows {
		for col := range cols {
			if grid[row][col] == 1 {
				// found one island trace

				queue := Queue{}
				queue.Enqueue(Cell{row, col, 0})
				queueTwo.Enqueue(Cell{row, col, 0})
				visited[row][col] = true

				for !queue.IsEmpty() {
					cell, _ := queue.Dequeue()

					for _, c := range cell.Boundaries() {
						if inbound(c) && !visited[c.row][c.col] && grid[c.row][c.col] == 1 {
							queue.Enqueue(c)
							queueTwo.Enqueue(c)
							visited[c.row][c.col] = true
						}
					}
				}

				break FirstIter
			}
		}
	}

	// find the bridge
	output := 0
	for !queueTwo.IsEmpty() {
		cell, _ := queueTwo.Dequeue()

		for _, c := range cell.Boundaries() {
			if inbound(c) && !visited[c.row][c.col] {
				if grid[c.row][c.col] == 0 {
					c.pathCount += 1
					queueTwo.Enqueue(c)
					visited[c.row][c.col] = true
				} else {
					// found second island
					if output > 0 {
						output = min(output, c.pathCount)
					} else {
						output = c.pathCount
					}
				}
			}
		}
	}

	return output
}

func main() {
	grid := [][]int{{1, 1, 1, 1, 1}, {1, 0, 0, 0, 1}, {1, 0, 1, 0, 1}, {1, 0, 0, 0, 1}, {1, 1, 1, 1, 1}}
	fmt.Println("Output", shortestBridge(grid))
}
