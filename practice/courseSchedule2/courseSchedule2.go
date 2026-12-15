package main

import "fmt"

func findOrder(numCourses int, prerequisites [][]int) []int {
	degreeCount := make([]int, numCourses)
	adjList := make([][]int, numCourses)
	for _, pre := range prerequisites {
		degreeCount[pre[0]] += 1
		adjList[pre[1]] = append(adjList[pre[1]], pre[0])
	}

	output := make([]int, 0, numCourses)
	queue := []int{}

	for i := range degreeCount {
		if degreeCount[i] == 0 {
			queue = append(queue, i)
		}
	}

	for len(queue) != 0 {
		node := queue[0]
		queue = queue[1:]
		output = append(output, node)

		for _, childNode := range adjList[node] {
			degreeCount[childNode] -= 1

			if degreeCount[childNode] == 0 {
				queue = append(queue, childNode)
			}
		}
	}

	if len(output) != numCourses {
		return []int{}
	}
	return output
}

func main() {
	fmt.Println("output", findOrder(4, [][]int{{1, 0}, {2, 0}, {3, 1}, {3, 2}}))
	fmt.Println("cycle", findOrder(3, [][]int{{1, 0}, {0, 1}}))
}
