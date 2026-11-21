package main

import "fmt"

func findJudge(n int, trust [][]int) int {
	if n == 1 {
		return 1
	}

	degree := make([]int, n+1)
	for _, t := range trust {
		degree[t[0]]--
		degree[t[1]]++
	}

	for i := 1; i <= n; i++ {
		if degree[i] == n-1 {
			return i
		}
	}

	return -1
}

func main() {
	// fmt.Println("output", findJudge(4, [][]int{{1, 3}, {1, 4}, {2, 3}, {2, 4}, {4, 3}}))
	fmt.Println("output", findJudge(2, [][]int{{1, 2}}))
}
