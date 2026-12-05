package src

import (
	"bufio"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func init() {
	Entryfns[5] = Day05
}

func Day05(input *bufio.Reader) {
	line, _, err := input.ReadLine()
	if err != nil { panic(err) }
	buttons := strings.Split(strings.Map(func(c rune) rune {
		if c == ']' || c == '[' { return -1 } else {return c} 
		},
		string(line)), " ")
	var b_actions = []func(int) int{}

	for _, btn := range buttons{
		switch true {
		case strings.Contains(btn, "*"): { /* multiply */
			b_actions = append(b_actions, multiplyFunc(btn))
		}
		case strings.Contains(btn, "/"): {/* divide */
			b_actions = append(b_actions, divideFunc(btn))
		}
		case strings.Contains(btn, ">"): {/* replace */
			b_actions = append(b_actions, replaceFunc(btn))
		}
		case strings.Contains(btn, "oct"): {/* octal */
			b_actions = append(b_actions, octalFunc(btn))
		}
		case strings.Contains(btn, "bksp"): {/* backspace */
			b_actions = append(b_actions, bkspFunc(btn))
		}
		default: {/* append number or 0 -> A */
			b_actions = append(b_actions, appendFunc(btn))
		}
		}
	}
	println("Sum: ", sum(b_actions))
	println("Sum part two: ", sumtask2(b_actions))
}
var allnumspart2 []int

func sum(actions []func(int)int) (sum int) {
	var allnums []int
	for _, action1 := range actions {
		sumi := action1(0)
		allnums = append(allnums, sumi)
		for _, action2 := range actions {
			sumj := action2(sumi)
			allnums = append(allnums, sumj)
			for _, action3 := range actions {
				allnums = append(allnums, action3(sumj))
			}
		}
	}
	slices.Sort(allnums)
	allnums = slices.Compact(allnums)
	for _, val := range allnums {
		sum += val
	}
	return
}

func sumtask2(actions []func(int)int) (sum int) {
	sumrecurse2(actions, 0)
	slices.Sort(allnumspart2)
	allnumspart2 = slices.Compact(allnumspart2)
	for _, val := range allnumspart2 {
		sum += val
	}
	return
}
func sumrecurse2(actions []func(int)int, startingvalue int) () {
	for _, action := range actions {
		sum1 := action(startingvalue)
		if slices.Contains(allnumspart2, sum1) {
			// Nothing happened, so this case will be handled somewhere alese
			continue
		}
		if len(strconv.Itoa(sum1)) <= 4{
			allnumspart2 = append(allnumspart2, sum1)
			sumrecurse2(actions, sum1)
		}
	}
	return
}
func multiplyFunc(str string) (fun func(int) int) {
	//println(btn, "contains *")
	numstr := strings.Map(func(c rune) rune { if c == '*' {return -1} else {return c}}, str)
	num, err:= strconv.Atoi(numstr)
	if err != nil { panic(err) }
	return func(v int) int {
		return num * v
	}
}

func divideFunc(str string) (func(int) int) {
	//println(str, "contains /")
	numstr := strings.Map(func(c rune) rune { if c == '/' {return -1} else {return c}}, str)
	num, err:= strconv.Atoi(numstr)
	if err != nil { panic(err) }
	return func(v int) int {
		return v / num
	}
}

func replaceFunc(str string) (func(int)int){
	//println(btn, "contains >")
	numstr := strings.Split(strings.Map(func(c rune) rune { 
		switch c {
		case '-': return ' '
		case '>': return -1
		default: return c
		}}, str), " ")
	return func(in int) int {
		replacedstr := strings.ReplaceAll(strconv.Itoa(in), numstr[0], numstr[1])
		res, err := strconv.Atoi(replacedstr)
		if err != nil { panic(err) }
		return res
	}
}

func octalFunc(_ string) (func(int)int) {
	//println(str, "contains oct")
	return func(in int) int {
		res, err := strconv.Atoi(fmt.Sprintf("%o", in))
		//println("From:", in, "To octal:", res)
		if err != nil { panic(err) }
		return res
	}
}

func bkspFunc(_ string) (func(int)int) {
	//println(str, "contains bksp")
	return func(in int) int {
		str := strconv.Itoa(in)
		//println("bksp: input string: ", str)
		if len(str) <= 1 { return 0 }
		res, err := strconv.Atoi(str[:len(str)-1])
		if err != nil { panic(err) }
		return res
	}
}

func appendFunc(str string) (func(int) int) {
	//println(str, "contains a number")
	num, err := strconv.Atoi(str)
	if err != nil { panic(err) }
	return func(in int)int {
		if in == 0 {
			return num
		}
		numstr := strconv.Itoa(in)
		numstr += str
		res, err := strconv.Atoi(numstr)
		if err != nil { panic(err) }
		return res
	}
}
