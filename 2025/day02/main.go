package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Range struct {
	first int
	last  int
}

func process_raw(data []byte) []Range {
	_range := []Range{}

	str := string(data)

	range_defs := strings.Split(str, ",")

	for i := range range_defs {
		// fmt.Println(range_defs[i])
		parts := strings.Split(range_defs[i], "-")
		f, err := strconv.Atoi(parts[0])
		l, err := strconv.Atoi(parts[1])

		if err != nil {
			panic("Invalid data")
		}

		_range = append(_range, Range{first: f, last: l})
	}

	return _range
}

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Printf("Failed to open file: %s", err.Error())
		os.Exit(1)
	}
	ranges := process_raw(data)
	count := 0
	for _, v := range ranges {
		for i := v.first; i < v.last; i++ {
			str_i := strconv.Itoa(i)
			mid := len(str_i) / 2
			check := str_i[:mid] == str_i[mid:]
			// fmt.Printf("%s %s -> Check is %t\t(%s)\n", str_i[:mid], str_i[mid:], check, str_i)
			if check {
				count += i
			}
		}
	}
	fmt.Println(count)
}
