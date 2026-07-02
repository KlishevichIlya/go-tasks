package main

import (
	"fmt"
)

func Reverse(s []int) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		tmp := s[i]
		s[i] = s[j]
		s[j] = tmp
	}
}

func Remove(s []int, x int) []int {
	i, j := 0, 0
	for i < len(s) {
		if s[i] != x {
			s[j] = s[i]
			j++
		}
		i++
	}
	return s[:j]
}

func MergeSortedSlices(a, b []int) []int {
	res := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] < b[j] {
			res = append(res, a[i])
			i++
		} else {
			res = append(res, b[j])
			j++
		}
	}
	if i < len(a) {
		res = append(res, a[i:]...)
	}
	if j < len(b) {
		res = append(res, b[j:]...)
	}
	return res
}

func MyAppend(s []int, x int) []int {
	if len(s) < cap(s) {
		s = s[:len(s)+1]
		s[len(s)-1] = x
		return s
	} else {
		newSlice := make([]int, len(s)+1, len(s)*2)
		copy(newSlice, s)
		newSlice[len(s)] = x
		return newSlice
	}
}

func main() {
	//Task 1 Reverse
	//original := []int{1, 2, 3, 4, 5}
	//Reverse(original)

	//Task 2 Remove
	//original := []int{1, 2, 2, 3, 4}
	//original = Remove(original, 2)

	// Task 3 Merge Sorted Slices
	// a := []int{1, 3, 5, 7}
	// b := []int{2, 4, 6}
	// original := MergeSortedSlices(a, b)

	// Taslk 4 MyAppend
	original := []int{1, 2, 3, 4, 5}

	fmt.Println(original)
}
