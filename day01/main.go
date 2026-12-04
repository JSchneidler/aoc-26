package main

import (
	"bufio"
	"cmp"
	_ "embed"
	"fmt"
	"io"
	"log"
	"maps"
	"slices"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

func main() {
	counts := countIds(strings.NewReader(input))

	keys := slices.Collect(maps.Keys(counts))
	slices.SortFunc(keys, func(a, b string) int {
		return cmp.Compare(counts[b], counts[a])
	})

	mult := 1
	for i := range 3 {
		n, err := strconv.Atoi(keys[i])
		if err != nil {
			log.Fatalf("input error: %v\n", err)
		}
		mult *= n
	}

	fmt.Println(mult)
}

func countIds(input io.Reader) map[string]int {
	m := map[string]int{}

	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		line := scanner.Text()
		if _, ok := m[line]; ok {
			m[line]++
		} else {
			m[line] = 1
		}
	}

	return m
}
