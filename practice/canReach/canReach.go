package main

import "fmt"

type Reach struct {
	index int
}

func canReach(arr []int, start int) bool {
	can := false
	lenArr := len(arr)
	visited := make([]bool, lenArr)

	type Queue []Reach
	q := Queue{}
	dequeue := func() Reach {
		temp := q
		q = temp[1:]
		return temp[0]
	}
	enqueue := func(r Reach) {
		q = append(q, r)
	}

	boundaries := func(r Reach) []Reach {
		left := r.index - arr[r.index]
		right := r.index + arr[r.index]
		output := []Reach{}
		if left >= 0 && left < lenArr && !visited[left] {
			output = append(output, Reach{left})
		}
		if right >= 0 && right < lenArr && !visited[right] {
			output = append(output, Reach{right})
		}

		return output
	}
	enqueue(Reach{start})

	for len(q) > 0 {
		r := dequeue()
		visited[r.index] = true
		if arr[r.index] == 0 {
			can = true
			break
		}
		// push left and right
		for _, br := range boundaries(r) {
			enqueue(br)
		}
	}

	return can
}

func main() {
	fmt.Println("output", canReach([]int{4, 2, 3, 0, 3, 1, 2}, 5))
	fmt.Println("output", canReach([]int{4, 2, 3, 0, 3, 1, 2}, 0))
	fmt.Println("output", canReach([]int{3, 0, 2, 1, 2}, 2))
}
