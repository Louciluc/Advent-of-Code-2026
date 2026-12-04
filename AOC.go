package main

import (
	"fmt"
	"os"
	"strconv"
	src "Advent-of-Code-2026/src"
	"bufio"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		println("No argument was given, exiting")
		return
	}

	daynum, err := strconv.Atoi(args[0])
	if err != nil {
		println("Error: ", err)
		panic(err)
	}
	println("Daynum: ", daynum)

	daystr := fmt.Sprintf("./input/%d.txt", daynum)
	file, err := os.Open(daystr)
	if err != nil {
		println("Error reading file: ", err)
		println("If no file exists, add a txt file with the name ?.txt in ./input/, where ? is the number of the day. Multiple digits only when necessary")
		panic(err)
	}
	defer file.Close()

	reader := bufio.NewReader(file)

	println("Pointer to reader: ", reader)
	src.Entryfns[daynum](reader)
}
