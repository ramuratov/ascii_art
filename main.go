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

	// 3. настраиваем окно вывода
	myChar := '5' // в одинарных кавычках! Мы проверяем цифру '0' из файла
	// формула для ascii art пока упрощенная для моего файла
	// допустим каждый блок в hello.txt занимает 1 строку
	start := int(myChar) - 48 //48 это код цифры '0' в таблице ASCII
	heigth := 1

	fmt.Printf("Выбрана буква: %c (Код: %d)\n", myChar, myChar)

	// 4. цикл который шагает по строкам
	for i := 0; i < heigth; i++ {
		// индекс текущей строки - это СТАРТ + ШАГ ЦИКЛА (i)
		currentIndex := start + i
		// проверка не выходим ли мы за пределы файла?
		if currentIndex < len(lines) {
			fmt.Println(lines[currentIndex])
		}
	}
}
