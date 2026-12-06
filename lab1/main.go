package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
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

func readFloat(prompt string) float64 {
	for {
		fmt.Print(prompt)
		line, _ := reader.ReadString('\n')
		line = strings.TrimSpace(line)
		line = strings.Replace(line, ",", ".", 1)
		f, err := strconv.ParseFloat(line, 64)
		if err != nil {
			fmt.Println("Ошибка")
			continue
		}
		return f
	}
}

func task1() {
	now := time.Now()
	fmt.Println("Полная дата и время:", now.Format("2006-01-02 15:04:05"))
	fmt.Println("Только дата:       ", now.Format("02.01.2006"))
	fmt.Println("Только время:      ", now.Format("15:04:05"))
	fmt.Println("День недели:       ", now.Weekday())
	fmt.Println()
}

func task2() {
	var i int = 123
	var f float64 = 1.23
	var s string = "Hello world!"
	var b bool = true

	fmt.Printf("int:     %d (тип %T)\n", i, i)
	fmt.Printf("float64: %.2f (тип %T)\n", f, f)
	fmt.Printf("string:  %q (тип %T)\n", s, s)
	fmt.Printf("bool:    %t (тип %T)\n", b, b)
	fmt.Println()
}

func task3() {
	age := 20
	ame := 3.22
	name := "Никита"
	isNikita := true

	fmt.Printf("age=%d, pi=%.5f, name=%s, isNikita=%t\n", age, ame, name, isNikita)
	fmt.Println()
}

func task4() {
	fmt.Println("Введите два целых числа для арифметических операций:")
	a := readInt("a = ")
	b := readInt("b = ")

	fmt.Printf("a = %d, b = %d\n", a, b)
	fmt.Printf("a + b = %d\n", a+b)
	fmt.Printf("a - b = %d\n", a-b)
	fmt.Printf("a * b = %d\n", a*b)

	if b != 0 {
		fmt.Printf("a / b = %d (целочисленное деление)\n", a/b)
		fmt.Printf("a %% b = %d (остаток)\n", a%b)
	} else {
		fmt.Println("Деление на ноль невозможно")
	}
	fmt.Println()
}

func sumAndDiff(x, y float64) (float64, float64) {
	return x + y, x - y
}

func task5() {
	fmt.Println("Введите два вещественных числа:")
	x := readFloat("x = ")
	y := readFloat("y = ")

	sum, diff := sumAndDiff(x, y)
	fmt.Printf("x = %.2f, y = %.2f\n", x, y)
	fmt.Printf("Сумма:    %.2f\n", sum)
	fmt.Printf("Разность: %.2f\n", diff)
	fmt.Println()
}

func average(a, b, c float64) float64 {
	return (a + b + c) / 3
}

func task6() {
	fmt.Println("Введите три числа для вычисления среднего:")
	a := readFloat("a = ")
	b := readFloat("b = ")
	c := readFloat("c = ")

	fmt.Printf("Числа: %.2f, %.2f, %.2f\n", a, b, c)
	fmt.Printf("Среднее: %.4f\n", average(a, b, c))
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
