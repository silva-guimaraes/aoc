package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type location interface {
	Get(map[string]location) (int, int)
}

type at struct {
	x, y int
}

func (a *at) Get(map[string]location) (int, int) {
	return a.x, a.y
}

//	func (a *at) String() string {
//		return fmt.Sprintf("is at %d,%d\n", a.x, a.y)
//	}
type relative struct {
	to     string
	dx, dy int
}

func (r *relative) Get(locations map[string]location) (int, int) {
	if _, ok := locations[r.to]; !ok {
		return 0, 0
	}
	x, y := locations[r.to].Get(locations)
	return x + r.dx, y + r.dy
}

//	func (r *relative) String() string {
//		return fmt.Sprintf("is %d,%d from %s\n", r.dx, r.dy, r.to)
//	}
type between struct {
	a, b string
}

func (b *between) Get(locations map[string]location) (int, int) {
	if _, ok := locations[b.a]; !ok {
		return 0, 0
	}
	if _, ok := locations[b.b]; !ok {
		return 0, 0
	}
	ax, ay := locations[b.a].Get(locations)
	bx, by := locations[b.b].Get(locations)
	rx, ry := ax+((bx-ax)/2), by+((ay-by)/2)
	return rx, ry
}

func main() {
	bs, _ := os.ReadFile("07.txt")
	lines := strings.Split(strings.TrimSpace(string(bs)), "\n")
	locations := map[string]location{}
	for i := range lines {
		split := strings.Split(lines[i], " ")
		loc := split[0]
		typ := split[2]
		switch typ {
		case "at":
			split2 := strings.Split(split[3], ",")
			x, _ := strconv.Atoi(split2[0])
			y, _ := strconv.Atoi(split2[1])
			locations[loc] = &at{x, y}
		case "between":
			a := split[3]
			b := split[5]
			locations[loc] = &between{a, b}
		default:
			split2 := strings.Split(split[2], ",")
			dx, _ := strconv.Atoi(split2[0])
			dy, _ := strconv.Atoi(split2[1])
			to := split[4]
			locations[loc] = &relative{to, dx, dy}
		}
	}
	// fmt.Println(locations)
	x, y := locations["SHOVEL"].Get(locations)
	fmt.Printf("%d,%d\n", x, y)
	minX, maxX, minY, maxY := 0, 0, 0, 0
	sumX, sumY := 0, 0
	realLocations := []string{}
	for k, v := range locations {
		x, y := v.Get(locations)
		minX, maxX = min(x, minX), max(x, maxX)
		minY, maxY = min(y, minY), max(y, maxY)
		sumX += x
		sumY += y
		if x != 0 && y != 0 {
			realLocations = append(realLocations, k)
		}
	}
	avgX, avgY := sumX/len(realLocations), sumY/len(realLocations)
	for _, k := range realLocations {
		x, y := locations[k].Get(locations)
		fmt.Printf("%-7s: %05d,%05d -- %05d,%05d\n", k, x, y, x-avgX, y-avgY)
	}
	fmt.Println("centróide:", avgX, avgY)
	// fmt.Println(sumX/len(realLocations), sumY/len(realLocations))
}
