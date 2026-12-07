package main

import "fmt"

type PathNode struct {
	val             int
	previousColor   string
	color           string
	earlierDistance int
}

type PathNodeQueue struct {
	nodes []PathNode
}

func (q *PathNodeQueue) Enqueue(node PathNode) {
	q.nodes = append(q.nodes, node)
}

func (q *PathNodeQueue) Dequeue() (PathNode, bool) {
	if len(q.nodes) == 0 {
		return PathNode{}, false
	}
	node := q.nodes[0]
	q.nodes = q.nodes[1:]
	return node, true
}

func (q *PathNodeQueue) IsEmpty() bool {
	return len(q.nodes) == 0
}

type Edge struct {
	destination int
	color       string
}

func shortestAlternatingPaths(n int, redEdges [][]int, blueEdges [][]int) []int {
	pathEdges := map[int][]Edge{}

	for _, edge := range redEdges {
		source := edge[0]
		destination := edge[1]
		pathEdges[source] = append(pathEdges[source], Edge{destination: destination, color: "red"})
	}
	for _, edge := range blueEdges {
		source := edge[0]
		destination := edge[1]
		pathEdges[source] = append(pathEdges[source], Edge{destination: destination, color: "blue"})
	}

	// create queue
	q := PathNodeQueue{}
	q.Enqueue(PathNode{val: 0, earlierDistance: 0, previousColor: "", color: ""})

	// visited shortestPaths track
	var visited map[int]int = make(map[int]int)
	for !q.IsEmpty() {
		pn, _ := q.Dequeue()
		// validate if previous color is different
		// fmt.Printf("PathNode: val=%d, previousColor=%q, color=%q, earlierDistance=%d\n", pn.val, pn.previousColor, pn.color, pn.earlierDistance)

		value, exists := visited[pn.val]
		if exists {
			if pn.previousColor != "" && pn.previousColor == pn.color {
				continue
			}
			if value > (pn.earlierDistance+1) || value == -1 {
				visited[pn.val] = pn.earlierDistance + 1
			} else {
				continue
			}
		} else {
			if pn.previousColor != "" && pn.previousColor == pn.color {
				visited[pn.val] = -1
				continue
			}
			visited[pn.val] = pn.earlierDistance
		}

		// fmt.Println("PathEdges for pn", pathEdges, pn)
		for _, pnEdge := range pathEdges[pn.val] {
			q.Enqueue(PathNode{val: pnEdge.destination, earlierDistance: pn.earlierDistance + 1, previousColor: pn.color, color: pnEdge.color})
		}

	}

	out := make([]int, n)

	for a := range n {
		val, exists := visited[a]
		if exists {
			out[a] = val
		} else {
			out[a] = -1
		}
	}

	return out
}

func main() {
	// result := shortestAlternatingPaths(3, [][]int{{0, 1}}, [][]int{{2, 1}})
	// fmt.Println("Result", result)
	result := shortestAlternatingPaths(3, [][]int{{0, 1}, {0, 2}}, [][]int{{1, 0}})
	fmt.Println("Result", result)
}
