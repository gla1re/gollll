package shapes

import (
	"fmt"
	"math"
	"strings"
)

type Shape interface {
	area() float64
	perimeter() float64
}
type Rectangle struct {
	width  float64
	height float64
}
type Circle struct {
	radius float64
}
type Square struct {
	side float64
}

type Triangle struct {
	sidea float64
	sideb float64
	sidec float64
}

func (r Rectangle) area() float64 {
	return r.width * r.height
}
func (r Rectangle) perimeter() float64 {
	return 2*r.width + 2*r.height
}
func (c Circle) area() float64 {
	return math.Pi * c.radius * c.radius
}
func (c Circle) perimeter() float64 {
	return 2 * math.Pi * c.radius
}
func (s Square) area() float64 {
	return math.Pow(s.side, 2)
}
func (s Square) perimeter() float64 {
	return 4 * s.side
}
func (t Triangle) area() float64 {
	s := (t.sidea + t.sideb + t.sidec) / 2
	return math.Sqrt(s * (s - t.sidea) * (s - t.sideb) * (s - t.sidec))
}
func (t Triangle) perimeter() float64 {
	return (t.sidea + t.sideb + t.sidec)
}
func Run() {
	list := []Shape{
		Rectangle{width: 3, height: 4},
		Circle{radius: 1},
		Square{side: 2},
		Triangle{sidea: 3, sideb: 4, sidec: 5},
	}
	for _, s := range list {
		name := strings.TrimPrefix(fmt.Sprintf("%T", s), "shapes.")
		fmt.Printf("%s area: %.2f perimeter: %.2f\n", name, s.area(), s.perimeter())
	}
}
