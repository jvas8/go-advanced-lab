package main

import (
	"errors"
	"fmt"
	"os"
)

//PART 1 FUNCTIONS

func Factorial(n int) (int, error) {
	if n < 0 {
		return 0, errors.New("factorial is not defined for negative numbers")
	}

	result := 1
	for i := 1; i <= n; i++ {
		result *= i
	}

	return result, nil

}

func IsPrime(n int) (bool, error) {

	if n < 2 {
		return false, errors.New("prime check requires number >= 2")
	}

	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false, nil
		}
	}

	return true, nil

}

func Power(base, exponent int) (int, error) {
	if exponent < 0 {
		return 0, errors.New("negative exponents not supported")
	}

	result := 1
	for i := 0; i < exponent; i++ {
		result *= base
	}

	return result, nil
}

// PART 2 FUNCTIONS
func MakeCounter(start int) func() int {
	count := start

	return func() int {
		count++
		return count
	}
}

func MakeMultiplier(factor int) func(int) int {
	return func(x int) int {
		return x * factor
	}
}

func MakeAccumulator(initial int) (func(int), func(int), func() int) {
	value := initial

	add := func(x int) {
		value += x
	}

	subtract := func(x int) {
		value -= x
	}

	get := func() int {
		return value
	}

	return add, subtract, get
}

// PART 3 FUNCTIONS
func Apply(nums []int, operation func(int) int) []int {
	result := make([]int, len(nums))

	for i, v := range nums {
		result[i] = operation(v)
	}

	return result

}

func Filter(nums []int, predicate func(int) bool) []int {
	result := []int{}

	for _, v := range nums {
		if predicate(v) {
			result = append(result, v)
		}
	}

	return result

}

func Reduce(nums []int, initial int, operation func(accumulator, current int) int) int {
	acc := initial

	for _, v := range nums {
		acc = operation(acc, v)
	}

	return acc
}

func Compose(f func(int) int, g func(int) int) func(int) int {
	return func(x int) int {
		return f(g(x))
	}
}

// PART 4 FUNCTIONS
func ExploreProcess() {
	// A process ID uniquely identifies a running program in the OS
	currentPID := os.Getpid()
	fmt.Println("=== Process Information ===")
	fmt.Println("Current Process ID:", currentPID)

	// The parent process is the process that started this program
	parentPID := os.Getppid()
	fmt.Println("Parent Process ID:", parentPID)

	data := []int{1, 2, 3, 4, 5}

	fmt.Printf("Memory address of slice: %p\n", &data)

	fmt.Printf("Memory address of first element: %p\n", &data[0])

	fmt.Println("Note: Other processes cannot access these memory addresses due to process isolation.")
	// Process isolation means each process has its own memory space
	// One process cannot directly read/write another process's memory
}

// PART 5 FUNCTIONS
func DoubleValue(x int) {
	x = x * x
	// It will NOT modify the original value because x is passed by value.
	// A copy of the original variable is created, and only the copy is changed.
}

func DoublePointer(x *int) {
	*x = *x * *x
	// It WILL modify the original value because a pointer to the variable was passed.
	// The function changes the value at the memory address of the original variable.

}
func CreateOnStack() int {
	a := 67
	return a
	//This variable stays on the stack
}

func CreateOnHeap() *int {
	b := 18
	return &b
	//This variable escapes to the heap
}

func SwapValues(a, b int) (int, int) {
	temp := a
	a = b
	b = temp
	return a, b
}
func SwapPointers(a, b *int) {
	temp := *a
	*a = *b
	*b = temp
}

func main() {
	ExploreProcess()
}
