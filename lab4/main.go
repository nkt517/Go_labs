package main

import (
	"bufio"
	"fmt"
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

func readIntsLine(prompt string) []int {
	for {
		fmt.Print(prompt)
		line, _ := reader.ReadString('\n')
		line = strings.TrimSpace(line)
		if line == "" {
			fmt.Println("Ошибка: пустая строка.")
			continue
		}
		parts := strings.Fields(line)
		nums := make([]int, 0, len(parts))
		ok := true
		for _, p := range parts {
			n, err := strconv.Atoi(p)
			if err != nil {
				fmt.Printf("Ошибка: \"%s\" — не число.\n", p)
				ok = false
				break
			}
			nums = append(nums, n)
		}
		if ok {
			return nums
		}
	}
}

func task1() {
	ages := map[string]int{
		"Иван":  25,
		"Мария": 30,
		"Пётр":  22,
	}

	ages["Ольга"] = 28

	fmt.Println("Записи в карте:")
	for name, age := range ages {
		fmt.Printf("%s — %d\n", name, age)
	}
	fmt.Println()
}

func averageAge(ages map[string]int) float64 {
	if len(ages) == 0 {
		return 0
	}
	sum := 0
	for _, age := range ages {
		sum += age
	}
	return float64(sum) / float64(len(ages))
}

func task2() {
	ages := map[string]int{
		"Иван":  25,
		"Мария": 30,
		"Пётр":  22,
	}
	fmt.Printf("Средний возраст: %.2f\n", averageAge(ages))
	fmt.Println()
}

func task3() {
	ages := map[string]int{
		"Иван":  25,
		"Мария": 30,
		"Пётр":  22,
	}

	fmt.Println("Исходная карта:")
	for name, age := range ages {
		fmt.Printf("%s — %d\n", name, age)
	}

	name := readString("Введите имя для удаления: ")
	if _, ok := ages[name]; ok {
		delete(ages, name)
		fmt.Printf("Запись \"%s\" удалена.\n", name)
	} else {
		fmt.Printf("Записи с именем \"%s\" нет.\n", name)
	}

	fmt.Println("Карта после удаления:")
	for n, a := range ages {
		fmt.Printf("%s — %d\n", n, a)
	}
	fmt.Println()
}

func task4() {
	s := readString("Введите строку: ")
	fmt.Println("В верхнем регистре:", strings.ToUpper(s))
	fmt.Println()
}

func task5() {
	nums := readIntsLine("Введите числа через пробел: ")
	sum := 0
	for _, n := range nums {
		sum += n
	}
	fmt.Printf("Сумма: %d\n", sum)
	fmt.Println()
}

func task6() {
	nums := readIntsLine("Введите массив целых чисел через пробел: ")
	fmt.Print("В обратном порядке: ")
	for i := len(nums) - 1; i >= 0; i-- {
		fmt.Print(nums[i], " ")
	}
	fmt.Println()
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
