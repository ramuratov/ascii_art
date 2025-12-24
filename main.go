package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	// 1 читаем файл
	content, err := os.ReadFile("standard.txt")
	if err != nil {
		fmt.Println("Ошибка: не удалось найти standart.txt проверь имя файла!", err)
		return
	}
	// 2. превращаем в слайс строк
	lines := strings.Split(string(content), "\n")

	fmt.Print("Введите символ (например, А или #): ")
	var input string
	fmt.Scanln(&input) // программа ждет воода символа в терминале
	if len(input) > 0 {
		myChar := input[0] //берем первый символ из того, что ввел пользователь

		// 2. Новая формула для standart.txt
		// Каждый символ занимает 9 строк Пробел (32) - первый
		start := (int(myChar)-32)*9 + 1
		heigth := 8 // Печатаем 8 строк графики
		fmt.Printf("Рисую символ: %c\n", myChar)

		// 3. Цикл вывода
		for i := 0; i < heigth; i++ {
			currentIndex := start + i
			if currentIndex < len(lines) {
				fmt.Println(lines[currentIndex])
			}
		}
	}
}
