package shapes

import(
	"fmt"
	"math"
)

type Shape interface{
	Area() float64
	Perimeter() float64
}

type Rectangle struct{
	Width float64
	Height float64
}

func(r Rectangle) Area() float64{
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64{
	return 2 * (r.Width + r.Height)
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64{
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64{
	return 2 * math.Pi * c.Radius
}

type Square struct {
	side float64
}

func (sq Square) Area() float64{
	return sq.side * sq.side
}

func(sq Square) Perimeter() float64{
	return 4 * sq.side
}

type Triangle struct{
	sidea float64
	sideb float64
	sidec float64
}

func (t Triangle) Perimeter() float64{
	return t.sidea + t.sideb+ t.sidec
}

func(t Triangle) Area() float64{
	s := t.Perimeter()/2
	return math.Sqrt(s* (s - t.sidea)*(s - t.sideb)*(s - t.sidec))
}

func PrintShapeDemo(){
	list := []Shape{
		Rectangle{Width: 3, Height: 4},
		Circle{Radius: 1},
		Square{side: 2},
		Triangle{sidea: 3, sideb: 4, sidec: 5},
	}
	
	for _, sh := range list{
		fmt.Printf("%T\narea: %.2f\nperimeter: %.2f\n\n", sh, sh.Area(), sh.Perimeter())
	}
}
