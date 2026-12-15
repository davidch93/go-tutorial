package rectangle

import (
	"fmt"
	"math"
)

func init() {
	fmt.Println("rectangle package initialized")
}

// Area returns the area of a rectangle.
func Area(len, wid float64) float64 {
	return len * wid
}

// Diagonal returns the diagonal length of a rectangle.
func Diagonal(len, wid float64) float64 {
	return math.Sqrt((len * len) + (wid * wid))
}
