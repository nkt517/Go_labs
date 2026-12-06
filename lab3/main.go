package main

import (
	"bufio"
	"fmt"
	"lab3/mathutils"
	"lab3/stringutils"
	"os"
	"strconv"
	"strings"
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

func task1and2() {
	n := readInt("Введите число для факториала: ")
	result, err := mathutils.Factorial(n)
	if err != nil {
		fmt.Println("Ошибка:", err)
	} else {
		fmt.Printf("%d! = %d\n", n, result)
	}
	fmt.Println()
}

func task3() {
	s := readString("Введите строку для переворота: ")
	fmt.Println("Перевёрнутая строка:", stringutils.Reverse(s))
	fmt.Println()
}

func task4() {
	var arr [5]int
	fmt.Println("Заполните массив из 5 целых чисел:")
	for i := 0; i < len(arr); i++ {
		arr[i] = readInt(fmt.Sprintf("arr[%d] = ", i))
	}
	fmt.Print("Массив: ")
	for _, v := range arr {
		fmt.Print(v, " ")
	}
	fmt.Println()
	fmt.Println()
}

func task5() {
	arr := [5]int{35, 54, 64, 12, 80}
	fmt.Println("Исходный массив:", arr)

	slice := arr[1:4]
	fmt.Println("Срез arr[1:4]:", slice)

	slice = append(slice, 60, 70)
	fmt.Println("После добавления 60, 70:", slice)

	index := 2
	slice = append(slice[:index], slice[index+1:]...)
	fmt.Printf("После удаления элемента с индексом %d: %v\n", index, slice)

	fmt.Println()
}

func task6() {
	words := []string{"кот", "программирование", "дом", "слон", "Go"}

	longest := ""
	for _, w := range words {
		if len([]rune(w)) > len([]rune(longest)) {
			longest = w
		}
	}

	fmt.Println("Срез строк:", words)
	fmt.Println("Самая длинная строка:", longest)
	fmt.Println()
}

func main() {
	task1and2()
	task3()
	task4()
	task5()
	task6()
}
