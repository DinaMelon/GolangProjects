package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// walkDir это обёртка над filepath.Walk которая рекурсивно проходит всё дерево каталогов
// вызывает заданную пользователем функцию fn только для файлов пропуская каталоги и возвращает ошибку
// если что-то пошло не так
// обход дерева каталогов
func walkDir(root string, fn func(path string, info fs.FileInfo) error) error { //fn функция обработчик
	//  которую вызываем для каждого файла
	return filepath.Walk(root, func(path string, info fs.FileInfo, err error) error { //задача filepath.Walk рекурсивно пройти дерево файлов
		// начиная с root и для каждого найденного пути вызывать переданную функцию func(path string, info fs.FileInfo, err error) error
		if err != nil { //info fs.FileInfo интерфейс с метаданными файла имя размер права время изменения
			//
			return err
		}
		if !info.IsDir() { //  только файлы
			return fn(path, info)
		} //filepath.Walk обходит дерево включая сам root
		return nil
	})
}

// 1 файл максимального размера
func findMaxFile(root string) (string, int64, error) {
	var maxFile string
	var maxSize int64

	err := walkDir(root, func(path string, info fs.FileInfo) error {
		if info.Size() > maxSize {
			maxSize = info.Size()
			maxFile = path
		}
		return nil
	})
	return maxFile, maxSize, err
}

// 2список файлов в заданном диапазоне размеров
func findFilesBySize(root string, minSize, maxSize int64) ([]string, error) {
	var result []string
	err := walkDir(root, func(path string, info fs.FileInfo) error {
		if info.Size() >= minSize && info.Size() <= maxSize {
			result = append(result, path)
		}
		return nil
	})
	return result, err
}

// 3Список файлов начинающихся с буквы
func findFilesByPrefix(root, prefix string) ([]string, error) {
	var result []string
	err := walkDir(root, func(path string, info fs.FileInfo) error {
		if strings.HasPrefix(info.Name(), prefix) {
			result = append(result, path)
		}
		return nil
	})
	return result, err
}

// 4 файлы созданные раньше заданной даты
func findFilesByDate(root string, before time.Time) ([]string, error) {
	var result []string
	err := walkDir(root, func(path string, info fs.FileInfo) error {
		if info.ModTime().Before(before) {
			result = append(result, path)
		}
		return nil
	})
	return result, err
}

// 5.  содержащ заданное слово
func findFilesByWord(root, word string) ([]string, error) {
	var result []string
	err := walkDir(root, func(path string, info fs.FileInfo) error {
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if strings.Contains(string(content), word) {
			result = append(result, path)
		}
		return nil
	})
	return result, err
}

func main() {
	root := "." // иекущий каталог

	// 1. макс размера
	maxFile, size, _ := findMaxFile(root)
	fmt.Println("Максимальный файл:", maxFile, "Размер:", size)

	// 2в диапазоне размеров
	filesBySize, _ := findFilesBySize(root, 8, 20)
	fmt.Println("Файлы размером 8-20 байт:", filesBySize)

	// 3 с буквы "a"
	filesByPrefix, _ := findFilesByPrefix(root, "a")
	fmt.Println("Файлы на 'a':", filesByPrefix)

	// 4 до дата
	filesByDate, _ := findFilesByDate(root, time.Date(2025, 9, 19, 0, 0, 0, 0, time.UTC))
	fmt.Println("Файлы до 19 сентября :", filesByDate)

	// 5с внутри словом a
	filesByWord, _ := findFilesByWord(root, "a")
	fmt.Println("Файлы содержащие a:", filesByWord)
}
