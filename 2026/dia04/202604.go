package main

import (
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
)

func compare(a, b string) bool {
	for i := range a {
		if b[i] == '?' {
			continue
		}
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func repeat(a, b string) string {
	return strings.Repeat(a, int(math.Ceil(float64(len(b))/float64(len(a)))))[:len(b)]
}

func canRepeat(a, b string) bool {
	return compare(repeat(a, b), b)
}

func getLetters(x string) (r []string) {
	m := map[string]bool{}
	for i := range x {
		if x[i] != '?' && m[string(x[i])] == false {
			r = append(r, string(x[i]))
			m[string(x[i])] = true
		}
	}
	return
}

func tryBFS(code string) int {
	letters := getLetters(code)
	if len(letters) < 2 {
		return 1
	}
	queue := letters
	for len(queue) > 0 {
		pop := queue[0]
		fmt.Printf("\r %s %d", pop, len(pop))
		if canRepeat(pop, code) {
			return len(pop)
		}
		for i := range letters {
			try := pop + letters[i]
			if compare(try, code) {
				queue = append(queue, try)
			}
		}
		queue = queue[1:]
		slices.SortFunc(queue, func(a, b string) int {
			return len(a) - len(b)
		})
	}
	panic("impossible")
}

func main() {
	bs, _ := os.ReadFile("teste2.txt")
	codes := strings.Split(strings.TrimSpace(string(bs)), "\n")
	sum := 0
	for _, code := range codes {
		sum += tryBFS(code)
	}
	fmt.Println(sum)
	fmt.Println(strings.Join(codes, ""))
	fmt.Println(tryBFS(strings.Join(codes, "")))
}
