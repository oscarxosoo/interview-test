package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	arr := [3][5]int{
		{1, 10, 20, 30, 40},
		{100, 110, 120, 130, 140},
		{200, 210, 220, 230, 240},
	}

	var nums []int
	for _, row := range arr {
		nums = append(nums, row[:]...)
	}

	rand.Seed(time.Now().UnixNano())

	for i := 0; i < 15; i++ {
		randIndex := rand.Intn(len(nums))
		fmt.Printf("Random %2d: %d\n", i+1, nums[randIndex])
	}
}
