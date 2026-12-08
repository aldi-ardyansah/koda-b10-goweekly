package goweekly4

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Volume() float64
}

type Tube struct {
	Radius float64
	Height float64
}

type Cube struct {
	Side float64
}

func (t Tube) Area() float64 {
	return 2 * math.Pi * t.Radius * (t.Radius + t.Height)
}

func (t Tube) Volume() float64 {
	return math.Pi * math.Pow(t.Radius, 2) * t.Height
}

func (c Cube) Area() float64 {
	return 6 * math.Pow(c.Side, 2)
}

func (c Cube) Volume() float64 {
	return math.Pow(c.Side, 3)
}

func Calculator(shapes []Shape) {
	for i, shape := range shapes {
		fmt.Printf("Bangun Ruang %d\n", i+1)
		fmt.Printf("Luas Permukaan: %.2f\n", shape.Area())
		fmt.Printf("Volume: %.2f\n", shape.Volume())
		fmt.Println()
	}
}
