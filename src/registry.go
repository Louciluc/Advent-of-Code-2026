package src

import (
	"bufio"
	"strconv"
)

var Entryfns = map[int]func(*bufio.Reader){/* Every day adds here itself */}

func init() {
	Entryfns[0] = func(r *bufio.Reader) {
			println("Day 0 doesnt exist! Try another day")
	}
}

func FileToInts(file *bufio.Reader) (output []int){
	var err error = nil
	for i:=0; err == nil; i++ {
		var line []byte
		var isPrefix bool
		line, isPrefix, err = file.ReadLine()
		if isPrefix || err != nil{
			println("EOF, or error, while reading a file: ", err.Error())
			println("isPrefix: ", isPrefix)
			println("Last read: ", line)
		}
		// println(line)
		var num int
		num, _ = strconv.Atoi(string(line))
		output = append(output, num)
	}
	println("\n")
	return
}

func FileToStrings(file *bufio.Reader) (output []string) {
	line, _, err := file.ReadLine()
	for ; err == nil; {
		output = append(output, string(line))
		line, _, err = file.ReadLine()
	}
	return
}
