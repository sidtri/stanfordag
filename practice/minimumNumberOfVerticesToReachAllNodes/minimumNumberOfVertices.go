package main

import "fmt"

func findSmallestSetOfVertices(n int, edges [][]int) []int {
	hasIncoming := make([]bool, n)

	for _, edge := range edges {
		hasIncoming[edge[1]] = true
	}

	fmt.Println("incoming", hasIncoming)
	var output []int
	for i, val := range hasIncoming {
		if val {
			continue
		}

		output = append(output, i)
	}

	return output
}

func main() {
	// fmt.Println("output", findSmallestSetOfVertices(6, [][]int{{0, 1}, {0, 2}, {2, 5}, {3, 4}, {4, 2}}))
	fmt.Println("output", findSmallestSetOfVertices(6, [][]int{{0, 1}, {0, 2}, {2, 5}, {3, 4}, {4, 2}}))
}
