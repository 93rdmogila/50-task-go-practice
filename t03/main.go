package main

import (
	"fmt"
	"runtime"
)

func main() {
	version := runtime.Version()
	goos := runtime.GOOS
	goarch := runtime.GOARCH
	numCpu := runtime.NumCPU()
	fmt.Println("Go version: ", version)
	fmt.Println("OS: ", goos)
	fmt.Println("Arch: ", goarch)
	fmt.Println("CPUs: ", numCpu)
}
