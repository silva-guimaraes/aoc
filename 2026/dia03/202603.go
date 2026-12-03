package main

import (
	"fmt"
	"os"
	"strings"
)

type ij struct{ i, j int }

func findSquare(grid []string, i, j int) (count int) {
	for k := 1; k+i < len(grid) && k+j < len(grid); k++ {
		ki, kj := k+i, k+j
		if grid[ki][kj] == '#' && grid[i][kj] == '#' && grid[ki][j] == '#' {
			count += 1
		}
	}
	return
}

func findRotated(grid []string, i, j int) (count int) {
	dir := []ij{{1, 1}}
	for k := 1; k < len(grid) && k < len(grid); k++ {
		for l := range k {
			grid[
		}
	}
	return
}

func main() {
	bs, _ := os.ReadFile("03.txt")
	grid := strings.Split(strings.TrimSpace(string(bs)), "\n")

	squares := 0
	rotatedSquares := 0
	for i := range grid {
		for j, c := range grid[i] {
			if c == '#' {
				squares += findSquare(grid, i, j)
				rotatedSquares += findRotated(grid, i, j)
			}
		}
	}
	fmt.Println(squares)
	fmt.Println(findRotated(grid))
}
