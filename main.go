package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

func main() {
	// 1. Проверка аргументов
	if len(os.Args) < 2 {
		return
	}
	banner := "standard"
	if len(os.Args) == 3 {
		banner = os.Args[2]
	}
	fileName := banner + ".txt"
	input := os.Args[1]
	if input == "" {
		return
	}

	// 2. Чтение файла
	content, err := os.ReadFile(fileName)
	if err != nil {
		fmt.Printf("Error: font '%s' not found\n", banner)
		return
	}

	cleanContent := strings.ReplaceAll(string(content), "\r\n", "\n")
	lines := strings.Split(cleanContent, "\n")
	words := strings.Split(input, "\\n")

	for _, word := range words {
		if word == "" {
			fmt.Println()
			continue
		}
		// Вызываем функцию и проверяем ошибку
		err := PrintASCII(word, lines)
		if err != nil {
			fmt.Printf("\nError: %v (word: '%s')\n", err, word)
			return
		}
	}
} // <--- Скобка ЗАКРЫВАЕТ функцию main

// 3. Функция печати (отдельно!)
func PrintASCII(word string, lines []string) error {
	// Сначала проверим ВЕСЬ ввод на ошибки, чтобы не печатать половину слова
	for _, char := range word {
		if char < 32 || char > 126 {
			return errors.New("character out of range")
		}
	}

	// Если всё ок — печатаем
	for i := 0; i < 8; i++ {
		for _, char := range word {
			start := GetIndex(char)
			if start+i < len(lines) {
				fmt.Print(lines[start+i])
			}
		}
		fmt.Println()
	}
	return nil // <--- Обязательно возвращаем nil, если всё прошло хорошо
}

func GetIndex(c rune) int {
	return (int(c)-32)*9 + 1
}
