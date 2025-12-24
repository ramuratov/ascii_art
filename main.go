package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	// 1 читаем аргумент командной строки (вместо Scanln)
	if len(os.Args) < 2 {
		return
	}
	input := os.Args[1]

	// 2. читаем шрифт
	content, err := os.ReadFile("standard.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	lines := strings.Split(string(content), "\n")

	// 3. Главный алгоритм Горизонтальная печать
	//внешний цикл 'i' идет от 0 до 7 (8 строк высоты каждой буквы)
	for i := 0; i < 8; i++ {
		// внутренний цикл 'char' перебирает буквы в моем слове
		for _, char := range input {
			// проверка символа
			if char < 32 || char > 126 {
				continue
			}
			// вычисляем индекс начала буквы
			start := (int(char)-32)*9 + 1
			// печатем i-тую строку текущей буквы
			// используем Print (без ln), чтобы буквы склеились в ряд
			if start+i < len(lines) {
				fmt.Print(lines[start+i])
			}
		}

		// когда все буквы напечатали свою i тую строку переходим на следующтй ряд Enter
		fmt.Println()
	}
}
