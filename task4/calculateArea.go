package task4

import "math"

type Geometry interface {
	Area() float64
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

type Rectangle struct{
	Width float64
	Height float64
}

func (r Rectangle) Area() float64{
	return r.Width * r.Height
}

func CalculateArea(shapes []Geometry) float64{
	var total float64

	for _,shape := range shapes{
		total += shape.Area()
	}
	return total
} 
