package main

import (
	"bufio"
	"fmt"
	"os"
	"unicode/utf8"
)

func show(s string) {
	fmt.Printf("%s | bytes=%d runes=%d", s, len(s), utf8.RuneCountInString(s))
}
func main() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Input line: ")
	if scanner.Scan() {
		s := scanner.Text()
		show(s)
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "read error: ", err)
	}

}
