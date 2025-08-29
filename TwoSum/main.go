package main

import "fmt"

func twoSum(nums []int, target int) []int {
	m := map[int]int{}

	for i, v := range nums {
		if val, ok := m[target-v]; ok {
			return []int{val, i}
		} else {
			m[v] = i
		}
	}

	return nil
}

func main() {
	nums := []int{2, 7, 11, 15}

	fmt.Println(twoSum(nums, 9))
}
