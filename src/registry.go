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
	for i:=0; err != nil; i++ {
		line, isPrefix, e := file.ReadLine()
		if !isPrefix || e != nil{
			println("Error, while reading a file: ", e)
			panic(err)
		}
		num, err := strconv.Atoi(string(line))
		output = append(output, num)
		if err != nil {
			println("End of file, or error: ", err)
		}
	}
	return
}
