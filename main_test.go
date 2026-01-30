package main

import "testing"

// PART 1 TESTING
func TestFactorial(t *testing.T) {
	tests := []struct {
		name    string
		input   int
		want    int
		wantErr bool
	}{
		{name: "factorial of 0", input: 0, want: 1, wantErr: false},
		{name: "factorial of 1", input: 1, want: 1, wantErr: false},
		{name: "factorial of 3", input: 3, want: 6, wantErr: false},
		{name: "factorial of 5", input: 5, want: 120, wantErr: false},
		{name: "factorial of 7", input: 7, want: 5040, wantErr: false},
		{name: "factorial negative number", input: -4, want: 0, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Factorial(tt.input)

			if (err != nil) != tt.wantErr {
				t.Errorf("Factorial() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if got != tt.want {
				t.Errorf("Factorial() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsPrime(t *testing.T) {
	tests := []struct {
		name    string
		input   int
		want    bool
		wantErr bool
	}{
		{name: "prime number 2", input: 2, want: true, wantErr: false},
		{name: "prime number 3", input: 3, want: true, wantErr: false},
		{name: "prime number 7", input: 7, want: true, wantErr: false},
		{name: "composite number 4", input: 4, want: false, wantErr: false},
		{name: "composite number 9", input: 9, want: false, wantErr: false},
		{name: "number less than 2", input: 1, want: false, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := IsPrime(tt.input)

			if (err != nil) != tt.wantErr {
				t.Errorf("IsPrime() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if got != tt.want {
				t.Errorf("IsPrime() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPower(t *testing.T) {
	tests := []struct {
		name    string
		base    int
		exp     int
		want    int
		wantErr bool
	}{
		{name: "power of 5^0", base: 5, exp: 0, want: 1, wantErr: false},
		{name: "power of 2^3", base: 2, exp: 3, want: 8, wantErr: false},
		{name: "power of 3^4", base: 3, exp: 4, want: 81, wantErr: false},
		{name: "power of 0^5", base: 0, exp: 5, want: 0, wantErr: false},
		{name: "negative exponent", base: 2, exp: -1, want: 0, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Power(tt.base, tt.exp)

			if (err != nil) != tt.wantErr {
				t.Errorf("Power() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if got != tt.want {
				t.Errorf("Power() = %v, want %v", got, tt.want)
			}
		})
	}
}

// PART 2 TESTING
func TestMakeCounter(t *testing.T) {
	counter1 := MakeCounter(0)
	counter2 := MakeCounter(10)

	if counter1() != 1 {
		t.Errorf("counter1 first call = %d, want 1", counter1())
	}

	if counter1() != 2 {
		t.Errorf("counter1 second call = %d, want 2", counter1())
	}

	if counter2() != 11 {
		t.Errorf("counter2 first call = %d, want 11", counter2())
	}

	if counter1() != 3 {
		t.Errorf("counter1 third call = %d, want 3", counter1())
	}
}

func TestMakeMultiplier(t *testing.T) {
	tests := []struct {
		name   string
		factor int
		input  int
		want   int
	}{
		{name: "double 5", factor: 2, input: 5, want: 10},
		{name: "triple 4", factor: 3, input: 4, want: 12},
		{name: "multiply by zero", factor: 0, input: 10, want: 0},
		{name: "negative factor", factor: -2, input: 3, want: -6},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mult := MakeMultiplier(tt.factor)
			got := mult(tt.input)

			if got != tt.want {
				t.Errorf("MakeMultiplier(%d)(%d) = %d, want %d",
					tt.factor, tt.input, got, tt.want)
			}
		})
	}
}

func TestMakeAccumulator(t *testing.T) {
	add, sub, get := MakeAccumulator(100)

	add(50)
	if get() != 150 {
		t.Errorf("after add, get() = %d, want 150", get())
	}

	sub(30)
	if get() != 120 {
		t.Errorf("after subtract, get() = %d, want 120", get())
	}

	add(10)
	if get() != 130 {
		t.Errorf("after second add, get() = %d, want 130", get())
	}
}

// PART 3 TESTING
func TestApply(t *testing.T) {
	nums := []int{1, 2, 3, 4}

	tests := []struct {
		name  string
		input []int
		op    func(int) int
		want  []int
	}{
		{name: "square", input: nums, op: func(x int) int { return x * x }, want: []int{1, 4, 9, 16}},
		{name: "double", input: nums, op: func(x int) int { return x * 2 }, want: []int{2, 4, 6, 8}},
		{name: "negate", input: nums, op: func(x int) int { return -x }, want: []int{-1, -2, -3, -4}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Apply(tt.input, tt.op)
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("Apply() = %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func TestFilter(t *testing.T) {
	nums := []int{-2, -1, 0, 1, 2, 3, 12}

	tests := []struct {
		name      string
		input     []int
		predicate func(int) bool
		want      []int
	}{
		{name: "even numbers", input: nums, predicate: func(x int) bool { return x%2 == 0 }, want: []int{-2, 0, 2, 12}},
		{name: "positive numbers", input: nums, predicate: func(x int) bool { return x > 0 }, want: []int{1, 2, 3, 12}},
		{name: "greater than 10", input: nums, predicate: func(x int) bool { return x > 10 }, want: []int{12}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Filter(tt.input, tt.predicate)
			if len(got) != len(tt.want) {
				t.Errorf("Filter() length = %d, want %d", len(got), len(tt.want))
				return
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("Filter() = %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func TestReduce(t *testing.T) {
	nums := []int{1, 2, 3, 4}

	tests := []struct {
		name    string
		input   []int
		initial int
		op      func(int, int) int
		want    int
	}{
		{name: "sum", input: nums, initial: 0, op: func(a, b int) int { return a + b }, want: 10},
		{name: "product", input: nums, initial: 1, op: func(a, b int) int { return a * b }, want: 24},
		{name: "max", input: nums, initial: nums[0], op: func(a, b int) int {
			if b > a {
				return b
			}
			return a
		}, want: 4},
		{name: "min", input: nums, initial: nums[0], op: func(a, b int) int {
			if b < a {
				return b
			}
			return a
		}, want: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Reduce(tt.input, tt.initial, tt.op)
			if got != tt.want {
				t.Errorf("Reduce() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestCompose(t *testing.T) {
	addTwo := func(x int) int { return x + 2 }
	double := func(x int) int { return x * 2 }
	negate := func(x int) int { return -x }

	tests := []struct {
		name  string
		f, g  func(int) int
		input int
		want  int
	}{
		{name: "double then addTwo", f: addTwo, g: double, input: 5, want: 12}, // f(g(x)) → addTwo(double(5)) = 12
		{name: "addTwo then double", f: double, g: addTwo, input: 5, want: 14}, // f(g(x)) → double(addTwo(5)) = 14
		{name: "negate then double", f: double, g: negate, input: 3, want: -6}, // double(negate(3)) = -6
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			composed := Compose(tt.f, tt.g)
			got := composed(tt.input)
			if got != tt.want {
				t.Errorf("Compose() = %d, want %d", got, tt.want)
			}
		})
	}
}

// PART 5 TESTS
func TestSwapValues(t *testing.T) {
	tests := []struct {
		name         string
		a, b         int
		wantA, wantB int
	}{
		{name: "swap 1 and 2", a: 1, b: 2, wantA: 2, wantB: 1},
		{name: "swap same values", a: 5, b: 5, wantA: 5, wantB: 5},
		{name: "swap negatives", a: -3, b: 7, wantA: 7, wantB: -3},
		{name: "swap zero", a: 0, b: 9, wantA: 9, wantB: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotA, gotB := SwapValues(tt.a, tt.b)
			if gotA != tt.wantA || gotB != tt.wantB {
				t.Errorf("SwapValues(%d, %d) = (%d, %d), want (%d, %d)", tt.a, tt.b, gotA, gotB, tt.wantA, tt.wantB)
			}
		})
	}
}

func TestSwapPointers(t *testing.T) {
	tests := []struct {
		name         string
		a, b         int
		wantA, wantB int
	}{
		{name: "swap 1 and 2", a: 1, b: 2, wantA: 2, wantB: 1},
		{name: "swap same values", a: 5, b: 5, wantA: 5, wantB: 5},
		{name: "swap negatives", a: -3, b: 7, wantA: 7, wantB: -3},
		{name: "swap zero", a: 0, b: 9, wantA: 9, wantB: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := tt.a
			b := tt.b
			SwapPointers(&a, &b)
			if a != tt.wantA || b != tt.wantB {
				t.Errorf("SwapPointers(%d, %d) = (%d, %d), want (%d, %d)", tt.a, tt.b, a, b, tt.wantA, tt.wantB)
			}
		})
	}
}

// BONUS TEST
func TestMakeMemoizedFactorial(t *testing.T) {
	fact := MakeMemoizedFactorial()

	tests := []struct {
		name    string
		input   int
		want    int
		wantErr bool
	}{
		{name: "factorial 0", input: 0, want: 1, wantErr: false},
		{name: "factorial 1", input: 1, want: 1, wantErr: false},
		{name: "factorial 5", input: 5, want: 120, wantErr: false},
		{name: "factorial 10", input: 10, want: 3628800, wantErr: false},
		{name: "negative input", input: -3, want: 0, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got1, err1 := fact(tt.input)
			got2, err2 := fact(tt.input)

			if (err1 != nil) != tt.wantErr {
				t.Errorf("First call: Factorial(%d) error = %v, wantErr %v", tt.input, err1, tt.wantErr)
			}
			if (err2 != nil) != tt.wantErr {
				t.Errorf("Second call: Factorial(%d) error = %v, wantErr %v", tt.input, err2, tt.wantErr)
			}
			if got1 != tt.want {
				t.Errorf("First call: Factorial(%d) = %d, want %d", tt.input, got1, tt.want)
			}
			if got2 != tt.want {
				t.Errorf("Second call: Factorial(%d) = %d, want %d (cache test)", tt.input, got2, tt.want)
			}
		})
	}
}
