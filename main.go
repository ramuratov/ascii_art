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
	banner := "standard" // по умолчанию
	if len(os.Args) == 3 {
		banner = os.Args[2] // если введели второй аргумент берем его
	}
	fileName := banner + ".txt"
	fmt.Println("Использую шрифт:", fileName) // временная проверка
	input := os.Args[1]
	if input == "" {
		return
	}

	// 2. читаем контент
	content, err := os.ReadFile(fileName)
	if err != nil { // если файла не существует, например опечатка в названии {
		fmt.Println("Error: font '$s' not found\n", banner)
		return
	}
	// ОЧИСТКА: Превращаем байты в строку и удаляем все \r (возврат каретки)
	cleanContent := strings.ReplaceAll(string(content), "\r\n", "\n")
	lines := strings.Split(cleanContent, "\n")
	// разрезаем ввод на части по символу переноса строки
	// важно в Go аргументы из терминала могут приходить как "\\n"
	words := strings.Split(input, "\\n")
	// внешний цикл по словам (каждое слово с новой строки)
	for _, word := range words {
		// если слово пустое (значит был двойной \n\n), просто печатем пустую строку
		if word == "" {
			fmt.Println()
			continue
		}
		// 3. Главный алгоритм Горизонтальная печать
		//внешний цикл 'i' идет от 0 до 7 (8 строк высоты каждой буквы)
		for i := 0; i < 8; i++ {
			// внутренний цикл 'char' перебирает буквы в моем слове
			for _, char := range word {
				displayChar := char

				// проверка символа
				if displayChar < 32 || displayChar > 126 {
					displayChar = '?'
				}
				// вычисляем индекс начала буквы
				start := GetIndex(displayChar)
				if start+i < len(lines) {
					fmt.Print(lines[start+i])
				}
			}
			// когда все буквы напечатали свою i тую строку переходим на следующтй ряд Enter
			fmt.Println()
		}
	}
}
func GetIndex(c rune) int {
	return (int(c)-32)*9 + 1
}
