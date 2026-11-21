package main

import "fmt"

func findJudge(n int, trust [][]int) int {
	if len(trust) == 0 && n == 1 {
		return 1
	}
	degreeIn := make(map[int]int)
	degreeOut := make(map[int]int)

	for _, t := range trust {
		degreeIn[t[0]] += 1
		degreeOut[t[1]] += 1
	}

	for k, v := range degreeOut {
		if (v == (n - 1)) && degreeIn[k] == 0 {
			return k
		}
	}

	// fmt.Println("degreein", degreeIn)
	// fmt.Println("degreeout", degreeOut)
	return -1
}

func main() {
	// fmt.Println("output", findJudge(4, [][]int{{1, 3}, {1, 4}, {2, 3}, {2, 4}, {4, 3}}))
	fmt.Println("output", findJudge(2, [][]int{{1, 2}}))
}
