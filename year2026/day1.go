package year2026

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"

	"github.com/CerealBoy/adventofcode/shared"
)

func init() {
	days[1] = day1
}

func day1(ctx *shared.Context) error {
	debug := ctx.Debug
	f, _ := os.Open(shared.File(2026, 1, ctx.Test))
	scanner := bufio.NewScanner(f)

	nums := map[int]int{}
	keys := make([]int, 0)

	for scanner.Scan() {
		line := scanner.Text()

		n, _ := strconv.Atoi(line)

		if c, ok := nums[n]; !ok {
			nums[n] = 1
		} else {
			nums[n] = c + 1
		}
	}

	for key := range nums {
		keys = append(keys, key)
	}

	if debug {
		fmt.Printf("%#v\n", keys)
	}

	sort.SliceStable(keys, func(i, j int) bool {
		return nums[keys[i]] > nums[keys[j]]
	})

	println("Part 1:", keys[0]*keys[1]*keys[2])
	println("Part 2:", keys[len(keys)-1]*keys[len(keys)-2]*keys[len(keys)-3])

	return nil
}
