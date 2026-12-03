package main

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
)

const roygbv = "roygbv"

func check(the byte, at int) bool {
	return roygbv[at%len(roygbv)] == the
}

func find(the byte, at int) int {
	if check(the, at) {
		at += 1
	}
	for ; ; at++ {
		if check(the, at) {
			return at
		}
	}
}

func count(program string) (m map[string]int) {
	m = make(map[string]int)
	for _, c := range program {
		m[string(c)]++
	}
	return
}

func run(program string) (last int) {
	for i := range program {
		idx := find(program[i], last)
		last += idx - last
	}
	return
}

func best(program []string, count map[string]int) int {
	var bestRecur func(program []string, accum []string) int
	bestRecur = func(program []string, accum []string) int {
		if len(program) == 0 {
			var build strings.Builder
			for _, c := range accum {
				build.Write([]byte(strings.Repeat(c, count[c])))
			}
			return run(build.String())
		}
		m := 0
		for i := range program {
			take := program[i]
			rest := slices.Delete(slices.Clone(program), i, i+1)
			m = max(bestRecur(rest, append(accum, take)), m)
		}
		return m
	}
	return bestRecur(program, []string{})
}

func main() {
	bs, _ := os.ReadFile("02.txt")
	program := strings.TrimSpace(string(bs))
	fmt.Println(run(program))

	m := count(program)
	fmt.Println(best(slices.Collect(maps.Keys(m)), m))
}
