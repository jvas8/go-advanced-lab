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
