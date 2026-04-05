package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Product struct {
	Name     string  // название товара
	Category string  // категория товара
	Quantity int     // количество
	Price    float64 // цена
	Location string  // место хранения
}

// сами продукты типа БД
type Store struct {
	Products []Product
}

// если написать s Store то го передавал бы в функцию копию объекта Store то есть изменения внутри метода не затронули бы оригинал
func (s *Store) AddProduct(p Product) {
	s.Products = append(s.Products, p)
}

func (s *Store) RemoveProduct(name string) {
	var result []Product
	for _, p := range s.Products {
		//if strings.EqualFold(p.Name, name)
		if p.Name != name { // оставляем все кроме удаляемого
			result = append(result, p)
		}
	}
	s.Products = result
}

func (s *Store) FindByName(name string) []Product {
	var result []Product
	for _, p := range s.Products {
		if strings.EqualFold(p.Name, name) { // без учета регистра
			result = append(result, p)
		}
	}
	return result
}

// поиск по категории
func (s *Store) FindByCategory(category string) []Product {
	var result []Product
	for _, p := range s.Products {
		if strings.EqualFold(p.Category, category) {
			result = append(result, p)
		}
	}
	return result
}

// писк по диапазону цен в категории
func (s *Store) FindByPriceRange(category string, minPrice, maxPrice float64) []Product {
	var result []Product
	for _, p := range s.Products {
		if strings.EqualFold(p.Category, category) &&
			p.Price >= minPrice && p.Price <= maxPrice {
			result = append(result, p)
		}
	}
	return result
}

func (s *Store) SaveToFile(filename string) {
	file, _ := os.Create(filename) //первое значение присваивается переменной file а второе error отбрасывается с помощью _

	writer := bufio.NewWriter(file) //буфер чтобы данные собрались и в файл а не по одному
	for _, p := range s.Products {  //p копия элемента из структуры с продуктами
		line := fmt.Sprintf("%s;%s;%d;%.2f;%s\n", // Sprintf возвращает строку
			p.Name, p.Category, p.Quantity, p.Price, p.Location) //
		//%s строка
		// ;  разделитель полей
		// %d  целое число
		// %.2f  число с плавающей точкой с 2 знака после запятой
		// \n  символ новой строки в конце
		writer.WriteString(line) //записывает строку line в буфер Writer
	}
	writer.Flush() //из буфера в файл все данные сбрасываем
	file.Close()
}

func (s *Store) LoadFromFile(filename string) {
	file, _ := os.Open(filename)

	scanner := bufio.NewScanner(file) //читает построчно
	for scanner.Scan() {              // Scan() озвращает тру если успешно прочитал очередную строку
		line := scanner.Text()
		parts := strings.Split(line, ";") //возвращает []string типа таккого "a;b;c" будет []string{"a","b","c"}
		if len(parts) == 5 {              //если ровно 5 полей Name;Category;Quantity;Price;Location то
			qty, _ := strconv.Atoi(parts[2])             // Atoi преобразует поле Quantity в int. ошибку игнорируем _
			price, _ := strconv.ParseFloat(parts[3], 64) // строка s в float64
			p := Product{
				Name:     parts[0],
				Category: parts[1],
				Quantity: qty,
				Price:    price,
				Location: parts[4],
			}
			s.Products = append(s.Products, p) //обавляет p в конец s.Products
		}
	}
	file.Close()
}

func main() {
	store := Store{}

	store.AddProduct(Product{"Яблоко", "Фрукты", 50, 10.5, "Склад 1"})
	store.AddProduct(Product{"Банан", "Фрукты", 30, 12.0, "Склад 1"})
	store.AddProduct(Product{"Молоко", "Молочные", 20, 55.0, "Холодильник"})
	store.AddProduct(Product{"Сыр", "Молочные", 10, 200.0, "Холодильник"})

	store.SaveToFile("prod.txt")

	fmt.Println("Все товары  ")
	for _, p := range store.Products {
		fmt.Println(p)
	}

	// Поиск по названию
	fmt.Println("\nПоиск товара по названию  Сыр ")
	fmt.Println(store.FindByName("Сыр"))

	// Поиск по категории
	fmt.Println("\nТовары категории Фрукты   ")
	fmt.Println(store.FindByCategory("Фрукты"))

	// Поиск по диапазону цен
	fmt.Println("\nМолочные товары с ценой 50-150 ")
	fmt.Println(store.FindByPriceRange("Молочные", 50, 150))

	// Удаление
	store.RemoveProduct("Банан")
	fmt.Println("\nПосле удаления Банан  ")
	for _, p := range store.Products {
		fmt.Println(p)
	}

	// Загрузка товаров в тот же сторе
	store.LoadFromFile("prod1.txt")

	fmt.Println("\nВсе товары ")
	for _, p := range store.Products {
		fmt.Println(p)
	}

	// 	//в новый сторе
	// newStore := Store{}
	// newStore.LoadFromFile("prod1.txt")

	// // добавляем загруженные товары в основной сторе
	// store.Products = append(store.Products, newStore.Products...)

	// fmt.Println("\nВсе товары  ")
	// for _, p := range store.Products {
	//     fmt.Println(p)
	// }

}
