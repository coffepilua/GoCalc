package main

import (
	"errors"
	"fmt"
	"strings"
)

// Calculator содержит данные для вычисления
type Calculator struct {
	Numbers   []int
	Operators []string
}

// String собирает строковое представление выражения: "1 + 2 * 3"
func (c Calculator) String() string {
	var sb strings.Builder
	for i, num := range c.Numbers {
		sb.WriteString(fmt.Sprintf("%d", num))
		if i < len(c.Operators) {
			sb.WriteString(fmt.Sprintf(" %s ", c.Operators[i]))
		}
	}
	return sb.String()
}

// Calculate выполняет математические операции
func (c Calculator) Calculate() (int, error) {
	if len(c.Numbers) == 0 {
		return 0, nil
	}

	result := c.Numbers[0]
	for i, op := range c.Operators {
		nextNum := c.Numbers[i+1]
		switch op {
		case "+": result += nextNum
		case "-": result -= nextNum
		case "*": result *= nextNum
		case "/":
			if nextNum == 0 {
				return 0, errors.New("ошибка: деление на ноль")
			}
			result /= nextNum
		default:
			return 0, fmt.Errorf("неизвестный оператор: %s", op)
		}
	}
	return result, nil
}

func main() {
	calc := inputData()

	result, err := calc.Calculate()
	if err != nil {
		fmt.Printf("\n Ошибка: %v\n", err)
		return
	}

	fmt.Printf("\nРезультат: %s = %d\n", calc.String(), result)
}

// inputData отвечает только за ввод данных
func inputData() Calculator {
	var count int
	fmt.Print("Сколько чисел будет в выражении? ")
	_, err := fmt.Scan(&count)
	if err != nil || count < 1 {
		fmt.Println("Нужно ввести целое число больше 0")
		return inputData() // Рекурсия для повторного ввода
	}

	calc := Calculator{
		Numbers:   make([]int, 0, count),
		Operators: make([]string, 0, count-1),
	}

	for i := 0; i < count; i++ {
		var n int
		fmt.Printf("Число %d: ", i+1)
		if _, err := fmt.Scan(&n); err != nil {
			fmt.Println("Ошибка ввода, попробуйте еще раз.")
			i-- // Повторяем шаг
			continue
		}
		calc.Numbers = append(calc.Numbers, n)

		if i < count-1 {
			var op string
			fmt.Print("Оператор (+, -, *, /): ")
			fmt.Scan(&op)
			calc.Operators = append(calc.Operators, op)
		}
	}
	return calc
}