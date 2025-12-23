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
	start := 5  // указываем с какой строки начинаем
	heigth := 4 // сколько строк подряд хотим напечатать

	fmt.Printf("--- Печатаем %d строки, начиная с индекса %d ---\n", heigth, start)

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
