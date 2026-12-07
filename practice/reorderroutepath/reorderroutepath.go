// Input: n = 6, connections = [[0,1],[1,3],[2,3],[4,0],[4,5]]
// Output: 3
// Explanation: Change the direction of edges show in red such that each node can reach the node 0 (capital).
//

package main

import "fmt"

type GraphNode struct {
	val    int
	weight int
}

var output int

func minReorder(n int, connections [][]int) int {
	output = 0
	graph := make([][]GraphNode, n)

	for _, connection := range connections {
		edgeStart := connection[0]
		edgeEnd := connection[1]

		graph[edgeStart] = append(graph[edgeStart], GraphNode{edgeEnd, 1})
		graph[edgeEnd] = append(graph[edgeEnd], GraphNode{edgeStart, 0})
	}

	return dfs(graph, 0, make([]bool, n))
}

func dfs(graph [][]GraphNode, start int, visited []bool) int {
	visited[start] = true
	for _, v := range graph[start] {
		if !visited[v.val] {
			output += v.weight
			dfs(graph, v.val, visited)
		}
	}

	return output
}

func main() {
	output := minReorder(6, [][]int{{0, 1}, {1, 3}, {2, 3}, {4, 0}, {4, 5}})
	fmt.Println("output: ", output)

	fmt.Println("output:", minReorder(6, [][]int{{1, 0}, {1, 2}, {3, 2}, {3, 4}}))
}
