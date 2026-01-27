package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
)

func main() {
	data, err := os.Open("input.txt")
	pointer := 50
	zero_counter := 0
	if err != nil {
		panic(err)
	}
	defer data.Close()

	scanner := bufio.NewScanner(data)

	for scanner.Scan() {
		line := scanner.Text()

		direction_char := line[0]
		distance, err := strconv.Atoi(line[1:])
		if err != nil {
			if err == io.EOF {
				break
			}
			panic(err)
		}

		direction := 0
		switch direction_char {
		case byte('L'):
			direction = -1
		case byte('R'):
			direction = 1
		default:
			log.Fatal("Invalid direction")
		}

		for i := 0; i < distance; i++ {
			pointer += direction

			if pointer == 100 {
				pointer = 0
			}

			if pointer == -1 {
				pointer = 99
			}

			if pointer == 0 {
				zero_counter++
			}
		}

		fmt.Println("===========================================")
		fmt.Println(line)
		fmt.Printf("Pointer: %d\n", pointer)
		fmt.Printf("Zero counter: %d\n", zero_counter)
		fmt.Println("===========================================")
	}

}
