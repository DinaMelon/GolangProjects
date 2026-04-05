package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	// создаём строку больше 64КБ без пробелов
	longLine := strings.Repeat("a", 70000)
	file, _ := os.Create("test.txt")
	file.WriteString(longLine)
	file.Close()

	// читаем файл
	f, _ := os.Open("test.txt")
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		// просто пробегаем строки
	}

	// проверка ошибки
	if err := scanner.Err(); err != nil {
		fmt.Println("Ошибка чтения файла:", err)
	} else {
		fmt.Println("Файл прочитан успешно")
	}
}
