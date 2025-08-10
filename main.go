package main

import "fmt"

func main() {
	var arr [3]int
	arr[0] = 1
	arr[1] = 2
	arr[2] = 3
	fmt.Println("Mass = ", arr)

	nums := []int{1, 2, 3}
	nums = append(nums, 4, 5)
	fmt.Println("Slice = ", nums)

	fmt.Println("Brute for : ")
	for i := 0; i < len(nums); i++ {
		fmt.Println(nums[i])
	}

	fmt.Println("Range: ")
	for index, value := range nums {
		fmt.Printf("Index %d: Value %d\n", index, value)
	}
}
