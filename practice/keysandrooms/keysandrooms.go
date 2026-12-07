package main

import "fmt"

// write simple int queues

type Queue struct {
	items []int
}

func (q *Queue) Enqueue(val int) {
	q.items = append(q.items, val)
}

func (q *Queue) Dequeue() (int, bool) {
	if len(q.items) == 0 {
		return 0, false
	}
	val := q.items[0]
	q.items = q.items[1:]
	return val, true
}

func (q *Queue) IsEmpty() bool {
	return len(q.items) == 0
}

func canVisitAllRooms(rooms [][]int) bool {
	q := Queue{}

	q.Enqueue(0)

	visited := map[int]bool{}

	for !q.IsEmpty() {
		val, _ := q.Dequeue()
		if visited[val] {
			continue
		}

		visited[val] = true
		for _, c := range rooms[val] {
			q.Enqueue(c)
		}
	}

	totalVisited := len(visited)
	if totalVisited == len(rooms) {
		return true
	}

	return false
}

func main() {
	fmt.Println("Can Visit", canVisitAllRooms([][]int{{1}, {2}, {3}, {}}))
}
