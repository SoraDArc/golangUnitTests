package calculator

import "testing"

// go test project/calculator -v

func createErrorStr(t *testing.T, got, want float64) {
	if got != want {
		t.Errorf("Didn't match result! Got: %f want: %f", got, want)
	}
}

func TestAdditionNormal(t *testing.T) {
	got := Add(1, 2, 3, 4, 5, 10000)
	want := 10015.0
	createErrorStr(t, got, want)
}

func TestAdditionNegative(t *testing.T) {
	got := Add(-9, -1, -24, 16, -0)
	want := -18.0
	createErrorStr(t, got, want)
}
func TestAdditionBig(t *testing.T) {
	got := Add(9999999, 1, 500000, 250000)
	want := 10750000.0
	createErrorStr(t, got, want)
}

func TestDivision(t *testing.T) {
	got := Div(1024, 0)
	want := 0
	if got != want {
		t.Errorf("Zero division is bad!!! Must return 0.")
	}
}

func TestDivisionNormal(t *testing.T) {
	got := Div(1024, -32)
	want := -32
	if got != want {
		t.Errorf("Didn't match result! Got: %d want: %d", got, want)
	}
}

func TestBinPow(t *testing.T) {
	got := BinPow(2, 19)
	want := 524288
	if got != want {
		t.Errorf("Didn't match result! Got: %d want: %d", got, want)
	}
}
