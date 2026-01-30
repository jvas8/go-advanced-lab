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
	fmt.Println("Process Information")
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

func AnalyzeEscape() {
	fmt.Println("=== Escape Analysis Experiment ===")

	stackValue := CreateOnStack()
	fmt.Println("Value returned from CreateOnStack():", stackValue)

	heapPointer := CreateOnHeap()
	fmt.Println("Value returned from CreateOnHeap():", *heapPointer)

	//The local variable inside CreateOnHeap() escaped to the heap.
	//The local variable inside CreateOnStack() stayed on the stack.

	// In CreateOnHeap(), we returned a pointer to a local variable.
	// Go's compiler detects that this variable must survive after the
	// function returns, so it allocates it on the heap.

	//In CreateOnStack(), we returned the value itself (not a pointer),
	//so the value can safely be copied and the original variable stays on the stack.

	//"Escapes to heap" means the variable is stored in heap memory
	//instead of the stack so that it exists beyond the function's lifetime.
}

// BONUS FUNCTIONS
func MakeMemoizedFactorial() func(int) (int, error) {
	cache := map[int]int{}

	return func(n int) (int, error) {
		if n < 0 {
			return 0, errors.New("factorial is not defined for negative numbers")
		}

		if val, ok := cache[n]; ok {
			return val, nil
		}

		result := 1
		for i := 1; i <= n; i++ {
			result *= i
		}

		cache[n] = result
		return result, nil
	}
}

func Pipeline(nums []int, operations ...func(int) int) []int {
	result := make([]int, len(nums))
	copy(result, nums)

	for _, op := range operations {
		for i := range result {
			result[i] = op(result[i])
		}
	}

	return result
}

func TryAll(operations []func() error) []error {
	errorsSlice := make([]error, len(operations))

	for i, op := range operations {
		errorsSlice[i] = op()
	}

	return errorsSlice
}

func main() {
	// 1. Process Information
	fmt.Println("Process Information")
	ExploreProcess()

	// 2. Math Operations Demo
	fmt.Println("\nMath Operations")

	numsFactorial := []int{0, 5, 10}
	for _, n := range numsFactorial {
		if result, err := Factorial(n); err != nil {
			fmt.Printf("Factorial(%d) error: %v\n", n, err)
		} else {
			fmt.Printf("Factorial(%d) = %d\n", n, result)
		}
	}

	numsPrime := []int{17, 20, 25}
	for _, n := range numsPrime {
		if isP, err := IsPrime(n); err != nil {
			fmt.Printf("IsPrime(%d) error: %v\n", n, err)
		} else {
			fmt.Printf("IsPrime(%d) = %t\n", n, isP)
		}
	}

	powers := []struct {
		base, exp int
	}{
		{2, 8},
		{5, 3},
	}
	for _, p := range powers {
		if result, err := Power(p.base, p.exp); err != nil {
			fmt.Printf("Power(%d, %d) error: %v\n", p.base, p.exp, err)
		} else {
			fmt.Printf("Power(%d, %d) = %d\n", p.base, p.exp, result)
		}
	}

	// 3. Closure Demo
	fmt.Println("\nClosure Demonstration")

	counter1 := MakeCounter(0)
	counter2 := MakeCounter(100)

	fmt.Println("Counter1:", counter1())
	fmt.Println("Counter1:", counter1())
	fmt.Println("Counter2:", counter2())
	fmt.Println("Counter2:", counter2())
	fmt.Println("Counter1:", counter1())

	doubler := MakeMultiplier(2)
	tripler := MakeMultiplier(3)
	num := 5
	fmt.Printf("Doubler(%d) = %d\n", num, doubler(num))
	fmt.Printf("Tripler(%d) = %d\n", num, tripler(num))

	// 4. Higher-Order Functions Demo
	fmt.Println("\nHigher-Order Functions")

	slice := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	fmt.Println("Original:", slice)

	squared := Apply(slice, func(x int) int { return x * x })
	fmt.Println("Squared:", squared)

	evens := Filter(slice, func(x int) bool { return x%2 == 0 })
	fmt.Println("Even numbers:", evens)

	sum := Reduce(slice, 0, func(acc, curr int) int { return acc + curr })
	fmt.Println("Sum of original slice:", sum)

	doubleThenAdd10 := Compose(func(x int) int { return x + 10 }, func(x int) int { return x * 2 })
	fmt.Println("Compose double then add 10 on 5:", doubleThenAdd10(5))

	// 5. Pointer Demo
	fmt.Println("\nPointer Demonstration")

	a, b := 5, 10
	fmt.Printf("Before SwapValues: a=%d, b=%d\n", a, b)
	a1, b1 := SwapValues(a, b)
	fmt.Printf("After SwapValues: a=%d, b=%d (originals unchanged)\n", a, b)
	fmt.Printf("Returned swapped values: a=%d, b=%d\n", a1, b1)

	fmt.Printf("Before SwapPointers: a=%d, b=%d\n", a, b)
	SwapPointers(&a, &b)
	fmt.Printf("After SwapPointers: a=%d, b=%d (originals changed)\n", a, b)
}
