package main

import (
	"fmt"
	"math"
)

type Person struct {
	Name string
	Age  int
}

func (p Person) Info() string {
	return fmt.Sprintf("%s, %d лет", p.Name, p.Age)
}

func (p *Person) Birthday() {
	p.Age++
}

func task1() {
	p := Person{Name: "Никита", Age: 20}
	fmt.Println("Информация:", p.Info())
	fmt.Println()
}

func task2() {
	p := Person{Name: "Никитич", Age: 30}
	fmt.Println("До дня рождения:", p.Info())
	p.Birthday()
	fmt.Println("После дня рождения:", p.Info())
	fmt.Println()
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func task3() {
	c := Circle{Radius: 5}
	fmt.Printf("Радиус: %.2f, площадь круга: %.4f\n", c.Radius, c.Area())
	fmt.Println()
}

type Shape interface {
	Area() float64
}

type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func task4() {
	shapes := []Shape{
		Rectangle{Width: 4, Height: 6},
		Circle{Radius: 3},
	}
	for _, s := range shapes {
		fmt.Printf("%T, площадь = %.4f\n", s, s.Area())
	}
	fmt.Println()
}

func printAreas(shapes []Shape) {
	for i, s := range shapes {
		fmt.Printf("%d) %T — площадь: %.4f\n", i+1, s, s.Area())
	}
}

func task5() {
	shapes := []Shape{
		Rectangle{Width: 2, Height: 10},
		Circle{Radius: 1.5},
		Rectangle{Width: 7, Height: 3},
		Circle{Radius: 4},
	}
	printAreas(shapes)
	fmt.Println()
}

type Stringer interface {
	String() string
}

type Book struct {
	Title  string
	Author string
	Year   int
}

func (b Book) String() string {
	return fmt.Sprintf("\"%s\" — %s, %d г.", b.Title, b.Author, b.Year)
}

func task6() {
	books := []Stringer{
		Book{Title: "Война и мир", Author: "Л. Н. Толстой", Year: 1869},
		Book{Title: "Мастер и Маргарита", Author: "М. А. Булгаков", Year: 1967},
		Book{Title: "Преступление и наказание", Author: "Ф. М. Достоевский", Year: 1866},
	}
	for _, b := range books {
		fmt.Println(b.String())
	}
	fmt.Println()
}

func main() {
	task1()
	task2()
	task3()
	task4()
	task5()
	task6()
}
