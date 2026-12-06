package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"
)

var reader = bufio.NewReader(os.Stdin)

func readInt(prompt string) int {
	for {
		fmt.Print(prompt)
		line, _ := reader.ReadString('\n')
		line = strings.TrimSpace(line)
		n, err := strconv.Atoi(line)
		if err != nil {
			fmt.Println("Ошибка: введите целое число.")
			continue
		}
		return n
	}
}

func readString(prompt string) string {
	fmt.Print(prompt)
	line, _ := reader.ReadString('\n')
	return strings.TrimRight(line, "\r\n")
}

func task1() {
	n := readInt("Введите число: ")
	if n%2 == 0 {
		fmt.Printf("Число %d — чётное\n", n)
	} else {
		fmt.Printf("Число %d — нечётное\n", n)
	}
	fmt.Println()
}

func sign(n int) string {
	switch {
	case n > 0:
		return "Positive"
	case n < 0:
		return "Negative"
	default:
		return "Zero"
	}
}

func task2() {
	n := readInt("Введите число: ")
	fmt.Println(sign(n))
	fmt.Println()
}

func task3() {
	for i := 1; i <= 10; i++ {
		fmt.Println(i)
	}
	fmt.Println()
}

func strLength(s string) int {
	return utf8.RuneCountInString(s)
}

func task4() {
	s := readString("Введите строку: ")
	fmt.Printf("Длина строки: %d\n", strLength(s))
	fmt.Println()
}

type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func task5() {
	w := readInt("Ширина: ")
	h := readInt("Высота: ")
	r := Rectangle{Width: float64(w), Height: float64(h)}
	fmt.Printf("Площадь прямоугольника: %.2f\n", r.Area())
	fmt.Println()
}

func averageInt(a, b int) float64 {
	return float64(a+b) / 2
}

func task6() {
	a := readInt("a = ")
	b := readInt("b = ")
	fmt.Printf("Среднее значение: %.2f\n", averageInt(a, b))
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
