package calculator

func BinPow(x int, n int) int {
	if n == 0 {
		return 1
	}

	if n%2 == 1 {
		return BinPow(x, n-1) * x
	} else {
		temp := BinPow(x, n/2)
		return temp * temp
	}

}

func Add(numbers ...float64) float64 {
	var sum float64
	for i := 0; i < len(numbers); i++ {
		sum += numbers[i]
	}
	return sum
}

func Dif(x, y float64) float64 {
	return x - y
}

func Div(x, y int) int {
	if y == 0 {
		return 0
	}
	return x / y
}

func Mult(x, y int) int {
	return x * y
}

func Remainder(x, y int) int {
	return x % y
}
