package main

import (
	"fmt"
	"io/fs" //fs.DirEntry
	"os"
	"path/filepath" //WalkDir
	"strings"
)

// go run main.go
// 1
// функция которая из заданного каталога выбирает имена файлов изображений .jpg, .png
func GetImageFiles(dir string) []string {
	var images []string

	// WalkDir проходит по каталогу и вызывает функцию для каждого файла
	filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		//метод fs.DirEntry возвращает true если текущая запись директория и false если это обычный файл
		if !d.IsDir() { // если это не папка
			lower := d.Name() // d.Name() только имя файла без пути
			//lower := strings.ToLower(d.Name()) //.JPG PNG
			if strings.HasSuffix(lower, ".jpg") ||
				//strings.HasSuffix(lower, ".jpeg") ||
				strings.HasSuffix(lower, ".png") { //возвращает true если строка s заканчивается на .png
				images = append(images, d.Name())
			}
		}
		return nil //если нил то продолжать обход, если ненил обход остановится
	})
	return images
}

// 5  9
// ункция которая из заданного текстового файла находит слова с заданной длиной
// и считает колво таких слов
func FindWords(filename string, length int) ([]string, int) {
	data, _ := os.ReadFile(filename) // читаем файл

	text := string(data)
	words := strings.Fields(text)

	var result []string
	count := 0

	for _, w := range words {
		// убираем лишние символы
		c := strings.Trim(w, ".,!?;:\"'()[]{}")
		if len(c) == length {
			result = append(result, c)
			count++
		}
	}
	return result, count
}

// 8
// функция ищет самое длинное слово в тексте
func FindLongestWord(filename string) string {
	data, _ := os.ReadFile(filename) // читаем файл
	text := string(data)
	words := strings.Fields(text) //делит по пробелу

	longest := ""
	for _, w := range words {
		c := strings.Trim(w, ".,!?;:\"'()[]{}")
		if len(c) > len(longest) {
			longest = c
		}
	}
	return longest
}

func main() {
	// 1
	fmt.Println("----------------1--------------------")
	images := GetImageFiles(".") // текущая папка
	fmt.Println("Картинки ", images)

	// 5  9
	fmt.Println("\n----------------5 9--------------------")
	filename := "t.txt" //
	words, count := FindWords(filename, 5)
	fmt.Println("Слова из 5 букв ", words)
	fmt.Println("Колво слов из 5 букв ", count)

	// 8
	fmt.Println("\n----------------8--------------------")
	longest := FindLongestWord(filename)
	fmt.Println("Самое длинное слово ", longest)
}
