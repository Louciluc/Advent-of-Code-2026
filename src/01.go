// Comment
package src

import (
	"fmt"
	"slices"
	"bufio"
)

func init() {
	Entryfns[1] = Day01
}

const estimated_count int = 50

func remove_zeros(S []int) (res []int) {
	for _, value := range S {
		if value != 0 {
			res = append(res, value)
		}
	}
	// fmt.Printf("Length: %d ", len(res))
	return
}

func Day01(file *bufio.Reader) {
	var table [estimated_count][]int
	input := FileToInts(file)
	print(input)
	for _, in := range input {
		found := false
		for indx, list := range table {
			if slices.Contains(list, in) {
				table[indx+1] = append(table[indx+1], in)
				list = slices.DeleteFunc(list, func(value int) bool { return value == in })
				found = true
				table[indx] = remove_zeros(list)
			}
		}
		if !found {
			table[0] = append(table[0], in)
		}
	}
	//for i, list := range table {
		//table[i] = remove_zeros(list)
	//}
	count_low := 3
	var res_low [3]int
	for i, list := range table {
		fmt.Printf("Occured %d times: [", i + 1)
		for _, e := range list {
			fmt.Printf("%d, ", e)
			if count_low > 0 && e != 0 {
				res_low[count_low-1] = e
				count_low --
				fmt.Printf(" /- Saved number: %d -/  ", e)
			}
		}
		fmt.Printf("]\n")
	}
	product_low := res_low[0] * res_low[1] * res_low[2]
	fmt.Printf("Product_low: %d\n", product_low)

	// Reverse
	for i, j := 0, len(table)-1; i < j; i, j = i+1, j-1 {
		table[i], table[j] = table[j], table[i]
	}

	count := 3
	var res [3]int
	for i:=len(table)-1; i >= 0; i-- {
		list:=table[estimated_count-1-i]
		for _, e := range list {
			if count > 0 {
				res[count-1] = e
				count --
				fmt.Printf(" /- Saved number: %d -/  ", e)
			}
		}
	}
	product := res[0] * res[1] * res[2]
	fmt.Printf("Product: %d", product)
	fmt.Printf("\n")
}
