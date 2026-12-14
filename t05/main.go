package main

import (
	"bufio"
	"fmt"
	"os"

	"github.com/93rdmogila/50-task-go-practice/t05/greet"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Write name: ")
	if scanner.Scan() {
		var name string = scanner.Text()
		fmt.Print(greet.Hello(name))
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "read error: ", err)
	}
}
