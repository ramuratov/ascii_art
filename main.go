package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	// читаем файл
	content, err := os.ReadFile("hello.txt")
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	// превращаем байты в строку
	rawText := string(content)

	// режем на слайс строк
	lines := strings.Split(rawText, "\n")

	// экспериментируем со срезами (Slices)
	// выводим строки со 2 по 3 (индекс 1 и 2)
	if len(lines) >= 3 {
		subset := lines[1:3]
		fmt.Println("Вырезали строки с индексами 1 и 2:")
		for i, v := range subset {
			fmt.Printf("Элемент %d: %s\n", i, v)
		}
	}
}
