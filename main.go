package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	// ЧАСТЬ 1 работа с файлом
	content, err := os.ReadFile("hello.txt")
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	// превращаем байты в строку
	rawText := string(content)

	// режем на слайс строк
	lines := strings.Split(rawText, "\n")

	// ЧАСТЬ 2: Математика символов (новая)
	myChar := 'A' // Используем одинарные кавычки для типа rune

	fmt.Printf("Работаем с символом: %c (код: %d)\n", myChar, myChar)
	// представим что мы ищем индекс строки для буквы 'A'
	// по формуле : (код-32)*9+1
	startingLine := (int(myChar)-32)*9 + 1
	fmt.Printf("В файле шрифта буква %c начинается на строке номер: %d\n", myChar, startingLine)

	// проверим есть ли у нас столько строк в файле
	if len(lines) > 0 {
		fmt.Println("Всего строк в твоем файле hello.txt:", len(lines))
	}
}
