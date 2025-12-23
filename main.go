package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	// 1 читаем файл
	content, err := os.ReadFile("hello.txt")
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	// 2. превращаем в слайс строк
	lines := strings.Split(string(content), "\n")

	fmt.Print("Введите одну цифру: ")
	var input string
	fmt.Scanln(&input) // программа ждет воода цифры в терминале
	if len(input) > 0 {
		myChar := input[0] //берем первый символ из того, что ввел пользователь
		start := int(myChar) - 48

		heigth := 3
		for i := 0; i < heigth; i++ {
			currentIndex := start + i
			if currentIndex < len(lines) {
				fmt.Println(lines[currentIndex])
			}
		}
	}
}
