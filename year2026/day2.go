package year2026

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/CerealBoy/adventofcode/shared"
)

func init() {
	days[2] = day2
}

const (
	dataDay2 = "roygbv"
)

var (
	rev = map[string]int{
		"r": 0,
		"o": 1,
		"y": 2,
		"g": 3,
		"b": 4,
		"v": 5,
	}
	debug = false
)

func day2(ctx *shared.Context) error {
	count := 0

	debug = ctx.Debug
	f, _ := os.Open(shared.File(2026, 2, ctx.Test))
	scanner := bufio.NewScanner(f)
	scanner.Scan()

	line := strings.Split(scanner.Text(), "")

	for _, x := range line {
		currentLetter := string(dataDay2[count%6])

		if debug {
			println("Current letter is", currentLetter, "for position", count, "and moving to", x)
		}

		if currentLetter == x {
			count += 6
		} else {
			count += day2Offset(currentLetter, x)
		}
	}

	println("Part 1:", count)

	visualString := ""

	grouped := map[string]int{}
	for _, x := range line {
		grouped[x]++
	}

	if debug {
		fmt.Printf("Starting counts are %#v\n", grouped)
	}

	count = 0
	newLetter, distance := line[0], 0
	for range 6 {
		count += grouped[newLetter] * 6
		for range grouped[newLetter] {
			visualString += newLetter
		}

		delete(grouped, newLetter)

		newLetter, distance = day2Largest(newLetter, slices.Collect(maps.Keys(grouped)))
		count += distance
		grouped[newLetter]--
		visualString += newLetter

		if newLetter == "" {
			break
		}

		if debug {
			println("Next letter is:", newLetter, "about:", distance, "away")
		}
	}

	if debug {
		println("Visual string is", visualString, "with the input of", line)
	}

	println("Part 2:", count)
	return nil
}

func day2Offset(c, n string) int {
	d := rev[n] - rev[c]
	if d > 0 {
		return d
	}
	return d + 6
}

func day2Largest(c string, n []string) (string, int) {
	m, lett := 0, ""

	for _, x := range n {
		dis := day2Offset(c, x)
		if dis > m {
			m = dis
			lett = x
		}
	}

	if debug {
		println("Found", lett, "at a distance of", m, "within the input 'roygbv'")
	}

	return lett, m
}
