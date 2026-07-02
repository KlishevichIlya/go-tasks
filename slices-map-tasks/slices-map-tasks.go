package main

import "fmt"

// Task 1
// func main() {
// 	v := []int{3, 4, 1, 2, 5} // len = 5, cap = 5
// 	ap(v)
// 	sr(v)
// 	fmt.Println(v) // [1, 2, 3, 4, 5]
// }

// func ap(arr []int) {
// 	arr = append(arr, 10) //
// }

// func sr(arr []int) {
// 	sort.Ints(arr)
// }

// Task 2 IMPORTANT!
// func main() {
// 	var foo []int // nil, len = 0, cap = 0
// 	var bar []int // nil, len = 0, cap = 0

// 	foo = append(foo, 1) // foo = [1], len = 1, cap = 1
// 	foo = append(foo, 2) // foo = [1, 2], len = 2, cap = 2
// 	foo = append(foo, 3) // foo = [1, 2, 3], len = 3, cap = 4
// 	bar = append(foo, 4) // bar => ptr = A3, len = 4, cap = 4, foo => ptr = A3, len = 3, cap = 4, A3 = [1,2,3,4]
// 	foo = append(foo, 5) // foo = [1, 2, 3, 5], len = 4, cap = 4. затерли 4! Т.к. на предыдущем шаге в append не поменяли header у foo

// 	fmt.Println(foo, bar) // foo = [1, 2, 3, 4, 5], bar = [1, 2, 3, 4]
// }

// Task 3
// func main() {
// 	c := []string{"A", "B", "D", "E"}
// 	b := c[1:2]         // ["B"] len = 1, cap = 3
// 	b = append(b, "TT") // ["B", "TT"]
// 	fmt.Println(c)      // [A, B, TT, E]
// 	fmt.Println(b)      // [B, TT]
// }

// Task 4 Write to nil-map
// func main() {
// 	var m map[string]int // = make(map[string]int)
// 	for _, word := range []string{"hello", "world", "from", "the",
// 		"best", "language", "in", "the", "world"} {
// 		m[word]++
// 	}

// 	for k, v := range m {
// 		fmt.Println(k, v)
// 	}
// }

// Task 5
// func main() {
// 	mutate := func(a []int) {
// 		a[0] = 0 // [0, 2, 3, 4]
// 		a = append(a, 1)
// 		fmt.Println(a)
// 	}
// 	a := []int{1, 2, 3, 4} // len = 4, cap = 4
// 	mutate(a)
// 	fmt.Println(a) //[0, 2, 3, 4]
// }

// Task 6
// Approach 1
// func mod(a []int) {
// 	for i := range a {
// 		a[i] = 5
// 	}
// 	fmt.Println(a) //[5, 5, 5, 5]
// }
// func main() {
// 	sl := []int{1, 2, 3, 5}
// 	mod(sl)
// 	fmt.Println(sl) //[5, 5, 5, 5]
// }
//Approach 2
// func mod(a []int) {
// 	for i := range a {
// 		a[i] = 5
// 	}
// 	fmt.Println(a) //[5, 5, 5, 5]
// }
// func main() {
// 	sl := make([]int, 4, 8) // len = 4, cap = 8
// 	sl[0] = 1
// 	sl[1] = 2
// 	sl[2] = 3
// 	sl[3] = 5
// 	mod(sl)
// 	fmt.Println(sl) //[5, 5, 5, 5]
// }
// Approach 3
// func mod(a []int) {
// 	a = append(a, 125) // [1, 2, 3, 5, 125]
// 	for i := range a {
// 		a[i] = 5
// 	}
// 	fmt.Println(a) // [5, 5, 5, 5, 5]
// }
// func main() {
// 	sl := make([]int, 4, 8)
// 	sl[0] = 1
// 	sl[1] = 2
// 	sl[2] = 3
// 	sl[3] = 5
// 	mod(sl)
// 	fmt.Println(sl) // [5, 5, 5, 5]
// }

// Aproach 4
// func mod(a []int) {
// 	a = append(a, 125) // [1, 2, 3, 4, 5, 125]
// 	for i := range a {
// 		a[i] = 5
// 	}
// 	fmt.Println(a) // [5, 5, 5, 5, 5, 5]
// }
// func main() {
// 	sl := []int{1, 2, 3, 4, 5} // len = 5, cap = 5
// 	mod(sl)
// 	fmt.Println(sl) // [1, 2, 3, 4, 5]
// }

// Task 7
// func a(s []int) {
// 	s = append(s, 37) // [37] len = 4, cap = 8
// }

// func b(m map[int]int) {
// 	m[3] = 33 // add el to map
// }

// func main() {
// 	s := make([]int, 3, 8)    // len = 3, cap = 8 [0, 0, 0]
// 	m := make(map[int]int, 8) // cap = 8

// 	// add to slice
// 	a(s)
// 	println(s[3]) //? => panic out of range

// 	// add to map
// 	b(m)
// 	println(m[3]) //? => 33
// }

// Task 8
// Ap1
// func main() {
// 	a := []int{1, 2}  // len = 2, cap = 2 ptr = 0xa1  0xa1[1, 2]
// 	a = append(a, 3)  // len = 3, cap = 4 ptr = 0xa2  0xa2[1, 2, 3]
// 	b := append(a, 4) // b => len = 4, cap = 4, ptr=0xa2  0xa2[1, 2, 3, 4]; a => len = 3, cap = 4, ptr=0xa2  0xa2[1, 2, 3, _]
// 	c := append(a, 5) // len = 4, cap = 4, ptr=0xa2  0xa3[1, 2, 3, 5](поменяли underlying array)

// 	fmt.Println(b) // [1, 2, 3, 5]
// 	fmt.Println(c) // [1, 2, 3, 5]
// }

// Ap2
// func main() {
// 	a := []int{1, 2}  // len = 2, cap = 2 ptr = 0xa1  0xa1[1, 2]
// 	a = append(a, 3)  // len = 3, cap = 4 ptr = 0xa2  0xa2[1, 2, 3, _]
// 	a = append(a, 7)  // len = 4, cap = 4 ptr = 0xa2  0xa2[1, 2, 3, 7]
// 	b := append(a, 4) // b=> len = 5, cap = 8 ptr = 0xa3  0xa3[1, 2, 3, 7, 4, _, _, _]; a=> len = 4, cap = 4 ptr = 0xa2  0xa2[1, 2, 3, 7]
// 	c := append(a, 5) // c=> len = 5, cap = 8 ptr = 0xa4  0xa4[1, 2, 3, 7, 5, _, _, _]

// 	fmt.Println(b) //[1, 2, 3, 7, 4]
// 	fmt.Println(c) // [1, 2, 3, 7, 5]
// }

// Task 9
func main() {
	foo := make([]int, 0, 4)   // len = 0, cap = 4
	foo = append(foo, 1, 2, 3) // [1, 2, 3, _], len = 3, cap = 4
	bar := append(foo, 4)
	baz := append(foo, 5)

	fmt.Println(bar) // [1, 2, 3, 5]
	fmt.Println(baz) // [1, 2, 3, 5]
}
