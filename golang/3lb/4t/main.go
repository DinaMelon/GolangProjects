package main

import (
	"bufio"
	"errors" //для ошибок
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Книга
type Book struct {
	Title    string // название книги
	Author   string // автор
	Category string // категория, тематика
	Pages    int    // количество страниц
	Binding  string // тип переплета мягкий твёрдый
	HasPDF   bool   // наличие PDF версии
}

type Library struct {
	Books []Book
}

// Добавить книгу
func (l *Library) AddBook(b Book) {
	l.Books = append(l.Books, b)
}

// Удалить книгу по названию
func (l *Library) RemoveBook(title string) error { //error .если всё ок возвращается nil. при ошибке возвращ ненулевой error
	if title == "" { //errors.New возвращает значение типа error с текстом
		e := errors.New("название книги не может быть пустым")
		fmt.Println("Ошибка:", e) // выводим ошибку перед возвратом
		return e
	}
	var result []Book
	found := false //флаг того найдено или нет
	for _, b := range l.Books {
		if !strings.EqualFold(b.Title, title) { //сравнивает строки без учёта регистра
			result = append(result, b)
		} else {
			found = true //нашли
		}
	}
	if !found { //если не нашли то возвращаем ошибку и печатаем её
		wrapped := fmt.Errorf("книга '%s' не найдена", title)
		fmt.Println("Ошибка:", wrapped)
		return wrapped
	}
	l.Books = result
	return nil //успешный результат ошибки нет
}

// Поиск по названию
func (l *Library) FindByTitle(title string) ([]Book, error) {
	if title == "" { //при пустом title возвращаем nil и ошибку
		e := errors.New("название не может быть пустым")
		fmt.Println("Ошибка:", e)
		return nil, e
	}
	var result []Book
	for _, b := range l.Books {
		if strings.EqualFold(b.Title, title) {
			result = append(result, b)
		}
	}
	if len(result) == 0 { //Если не найдено — nil и ошибка
		wrapped := fmt.Errorf("книга с названием '%s' не найдена", title)
		fmt.Println("Ошибка:", wrapped)
		return nil, wrapped
	}
	return result, nil //Если найдены то result и nil
}

// Поиск по автору
func (l *Library) FindByAuthor(author string) ([]Book, error) {
	if author == "" {
		e := errors.New("имя автора не может быть пустым")
		fmt.Println("Ошибка:", e)
		return nil, e
	}
	var result []Book
	for _, b := range l.Books {
		if strings.EqualFold(b.Author, author) {
			result = append(result, b)
		}
	}
	if len(result) == 0 {
		wrapped := fmt.Errorf("книги автора '%s' не найдены", author)
		fmt.Println("Ошибка:", wrapped)
		return nil, wrapped
	}
	return result, nil
}

// Сохранить книги в файл
func (l *Library) SaveToFile(filename string) error {
	if filename == "" {
		e := errors.New("имя файла не может быть пустым")
		fmt.Println("Ошибка:", e)
		return e
	}

	file, err := os.Create(filename) //если ошибка произошла
	if err != nil {
		wrapped := fmt.Errorf("ошибка при создании файла: %w", err) //%w вставляет текст ошибки err в строку
		fmt.Println("Ошибка:", wrapped)                             // выводим перед возвратом
		return wrapped
	} //отложенное закрытие файла
	defer file.Close() //defer гарантирует что файл закроется в любом случае ошибка или успех. Это предотвращает утечки ресурсов

	writer := bufio.NewWriter(file)
	for _, b := range l.Books {
		line := fmt.Sprintf("%s;%s;%s;%d;%s;%t\n",
			b.Title, b.Author, b.Category, b.Pages, b.Binding, b.HasPDF)
		if _, err := writer.WriteString(line); err != nil {
			wrapped := fmt.Errorf("ошибка записи в файл: %w", err)
			fmt.Println("Ошибка:", wrapped)
			return wrapped
		}
	}
	if err := writer.Flush(); err != nil { //Flush может вернуть ошибку при записи на диск например диск полный
		//
		wrapped := fmt.Errorf("ошибка сохранения файла: %w", err)
		fmt.Println("Ошибка:", wrapped)
		return wrapped
	}
	return nil //если все ок то nil
}

// Загрузить книги из файла
func (l *Library) LoadFromFile(filename string) error {
	if filename == "" {
		e := errors.New("имя файла не может быть пустым")
		fmt.Println("Ошибка:", e)
		return e
	}

	file, err := os.Open(filename)
	if err != nil {
		wrapped := fmt.Errorf("ошибка при открытии файла: %w", err)
		fmt.Println("Ошибка:", wrapped)
		return wrapped
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Split(line, ";")
		if len(parts) != 6 {
			wrapped := fmt.Errorf("некорректный формат строки: %s", line) //%s строку возвр некорректную
			fmt.Println("Ошибка:", wrapped)
			return wrapped
		}
		pages, err := strconv.Atoi(parts[3])
		if err != nil {
			wrapped := fmt.Errorf("ошибка преобразования страниц: %w", err)
			fmt.Println("Ошибка:", wrapped)
			return wrapped
		}
		hasPDF, err := strconv.ParseBool(parts[5])
		if err != nil {
			wrapped := fmt.Errorf("ошибка преобразования PDF-поля: %w", err)
			fmt.Println("Ошибка:", wrapped)
			return wrapped
		}
		b := Book{
			Title:    parts[0],
			Author:   parts[1],
			Category: parts[2],
			Pages:    pages,
			Binding:  parts[4],
			HasPDF:   hasPDF,
		}
		l.Books = append(l.Books, b)
	}
	if err := scanner.Err(); err != nil {
		wrapped := fmt.Errorf("ошибка чтения файла: %w", err)
		fmt.Println("Ошибка:", wrapped)
		return wrapped
	}
	return nil
}

func main() {
	lib := Library{}

	// Добавляем книги
	lib.AddBook(Book{"Война и мир", "Лев Толстой", "Роман", 1225, "Твёрдый", true})
	lib.AddBook(Book{"Преступление и наказание", "Фёдор Достоевский", "Роман", 671, "Мягкий", false})
	lib.AddBook(Book{"Гарри Поттер", "Джоан Роулинг", "Фэнтези", 500, "Твёрдый", true})

	// Сохраняем в файл
	if err := lib.SaveToFile(""); err != nil {
		// дополнительно выводим в main
		fmt.Println("SaveToFile вернул ошибку:", err)
	} //десь ошибки не останавливаем программу а аккуратно обрабатываем показали пользователю и продолжаем

	fmt.Println("Все книги:")
	for _, b := range lib.Books {
		fmt.Println(b)
	}

	// Поиск по автору
	fmt.Println("\nКниги Достоевского:")
	if books, err := lib.FindByAuthor("Фёдор Достоевский"); err == nil {
		fmt.Println(books)
	} else {
		fmt.Println("Ошибка:", err)
	}

	// Поиск по названию
	fmt.Println("\nПоиск по названию 'Война и мир':")
	if books, err := lib.FindByTitle("Война и мир"); err == nil {
		fmt.Println(books)
	} else {
		fmt.Println("Ошибка:", err)
	}

	// Удаление
	if err := lib.RemoveBook("Гарри Поттер"); err != nil {
		fmt.Println("Ошибка:", err)
	}
	fmt.Println("\nПосле удаления 'Гарри Поттер':")
	for _, b := range lib.Books {
		fmt.Println(b)
	}

	// Загрузка в новый каталог
	newLib := Library{}
	if err := newLib.LoadFromFile("book1.txt"); err != nil {
		fmt.Println("Ошибка при загрузке в newLib:", err)
	}
	fmt.Println("\nЗагруженные книги:")
	for _, b := range newLib.Books {
		fmt.Println(b)
	}

}
