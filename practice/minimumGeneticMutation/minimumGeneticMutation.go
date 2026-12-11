package main

import "fmt"

func minMutation(startGene string, endGene string, bank []string) int {
	mutation := 0

	type AO struct {
		gene    string
		compare string
		sting   int
	}

	q := []AO{}

	include := func(tempAO AO) (int, bool) {
		for i, bankgene := range bank {
			if tempAO.gene == bankgene {
				return i, true
			}
		}
		return 0, false
	}
	pushCombinations := func(s AO) {
		gene := []rune(s.gene)
		for i := range gene {
			for _, comStr := range []rune("ACGT") {
				if gene[i] == comStr {
					continue
				}
				temp := string(gene[:i]) + string(comStr) + string(gene[i+1:])
				q = append(q, AO{string(temp), "", s.sting + 1})
			}
		}
	}
	findMatch := func(tempAO AO) (AO, bool) {
		if i, b := include(tempAO); b {
			if tempAO.gene == endGene {
				// found the item
				return tempAO, true
			}
			// remove item from bank
			bank = append(bank[:i], bank[i+1:]...)
			// push 24 items to quey for next match
			pushCombinations(tempAO)
		}

		return AO{}, false
	}

	pushCombinations(AO{startGene, "a", 0})

	for len(q) != 0 {
		qtemp := q
		a := qtemp[0]
		q = q[1:]
		ao, match := findMatch(a)
		if match {
			mutation = ao.sting
		}
	}

	return mutation
}

func main() {
	fmt.Println("output", minMutation("AACCGGTT", "AACCGGTA", []string{"AACCGGTA"}))
}
