package main

import "fmt"

func canFinish(numCourses int, prerequisites [][]int) bool {
	adjList := make([][]int, numCourses)
	for _, p := range prerequisites {
		adjList[p[0]] = append(adjList[p[0]], p[1])
	}

	const (
		notPick = iota
		inPath
		done
	)

	state := make([]int, numCourses)
	var dfs func(i int) bool
	dfs = func(i int) bool {
		switch state[i] {
		case inPath:
			return false
		case done:
			return true
		}

		state[i] = inPath

		for _, ii := range adjList[i] {
			if !dfs(ii) {
				return false
			}
		}

		state[i] = done
		return true
	}

	for i := range numCourses {
		if !dfs(i) {
			return false
		}
	}

	return true
}

func main() {
	fmt.Println("output", canFinish(2, [][]int{{1, 0}}))
	fmt.Println("output", canFinish(2, [][]int{{1, 0}, {0, 1}}))
}
