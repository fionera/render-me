package main

import "fmt"

func main() {
	start, end := 6704, 8850
	machines := 5
	framesPerMachine := (end - start) / machines

	curr := start
	for i := 0; i < machines; i++ {
		fmt.Printf("%d..%d\n", curr, min(curr+framesPerMachine, end))
		curr += framesPerMachine + 1
	}
}
