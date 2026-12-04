package src

import (
	"bufio"
	"log"
	"strings"
)

func init() {
	Entryfns[4] = Day04
}

func Day04(file *bufio.Reader){
	var err error
	var sum int
	var wholefile []byte
	for err == nil {
		var line []byte
		line, _, err = file.ReadLine()
		wholefile = append(wholefile, line...)
		//println(string(line))
		pattern := findCheapestPattern(line)
		sum += len(pattern)
	}
	println("Sum: ", sum)

	println("\n++++Starting part 2++++\n")
	maxTimes = 100000
	println("Length: ", len(findCheapestPattern(wholefile)))
}

func findCheapestPattern(line []byte) (pattern []byte) {
	// Brute force
	for _, char := range line {
		pattern = append(pattern, char)
		var wrongpos []int
		var newpattern []byte
		newpattern, wrongpos = patternWorksQM(pattern, line)
		if len(wrongpos) == 0 { 
			// nothing wrong, found solution, exit
			println("+Found pattern: ", string(newpattern))
			return newpattern
		} 
	}
	// Error nothing found
	// This never happened I think
	return
}

var maxTimes = 10
func patternWorksQM(pattern[]byte, line []byte) (newpattern []byte, wrongpos []int) {
	if string(line) == strings.Repeat("?", len(line)) {
		//println("+Edgecase found, only ?")
		newpattern = []byte{'x'}
		wrongpos = []int{}
		return
	}
	//println("-Input pattern: ", string(pattern))
	newpattern = clone(pattern)
	// Outer loop can be a while loop, but in case anything goes wrong its limited
	// For one line 10 times is more than enough
	for m:=0; m<maxTimes; m++ {
		wrongpos = []int{}
		repeat := false
		for i, char := range line {
			if char == '?' { continue }
			if newpattern[i%len(pattern)] == '?'{
				newpattern[i%len(pattern)] = char
				// pattern changed, restart
				repeat = true
				break
			}
			if newpattern[i%len(pattern)] ^ char != 0 {
				// mismatch
				//println("-mismatch at ", i+1, ", String: ", string(line), ", Pattern: ", string(newpattern))
				wrongpos = append(wrongpos, i)
				continue
			}
		}
		if !repeat {
			return
		}
	}
	println("Error, optimizing didnt finish after ", maxTimes, " times")
	log.Fatalln("Error, (infinite) loop broken")
	return
}

func clone(input []byte) (out []byte) {
	for _, char := range input {
		out = append(out, char)
	}
	return
}
