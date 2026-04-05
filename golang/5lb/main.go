package main

// Горутины — это потоки, управляемые средой выполнения Go
// можно запускать десятки и сотни тысяч горутин одновременно
// Если в системе несколько ядер, горутины могут выполняться параллельно на разных ядрах

//  Каналы — это трубы для связи между горутинами
//  Они позволяют одной горутине отправлять данные, а другой — получать их

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"
)

// Поиск мин
func findMin(arr []int, ch chan int) { // тип канала chan
	fmt.Println("[Горутина findMin] запущена")
	min := arr[0]
	for _, v := range arr {
		if v < min {
			min = v
		}
	}
	time.Sleep(500 * time.Millisecond) // уснула 0.5 секунды
	ch <- min                          // Отправка данных
	// Отправка результата в канал Горутина блокируется здес пока главная меин горутина не прочитает значение

}

// Поиск макс
func findMax(arr []int, ch chan int) {
	fmt.Println("[Горутина findMax] запущена")
	max := arr[0]
	for _, v := range arr {
		if v > max {
			max = v
		}
	}
	time.Sleep(500 * time.Millisecond) //0.5 секунды
	ch <- max

}

// Подсчет слов
func countWords(text string, ch chan int) {
	fmt.Println("[Горутина countWords] запущена")
	words := strings.Fields(text)
	time.Sleep(400 * time.Millisecond)
	ch <- len(words)

}

// Самое длинное слово
func findLongestWord(text string, ch chan string) {
	fmt.Println("[Горутина findLongestWord] запущена")
	words := strings.Fields(text)
	longest := ""
	for _, w := range words {
		if len(w) > len(longest) {
			longest = w
		}
	}
	time.Sleep(400 * time.Millisecond)
	ch <- longest

}

func main() {
	//
	arr := []int{5, 8, -2, 14, 0, 7, -9, 20}

	minCh := make(chan int) //создает канал для передачи целых чисел
	maxCh := make(chan int)

	go findMin(arr, minCh)
	go findMax(arr, maxCh)

	// текст из файла
	file, _ := os.Open("xt.txt")

	scanner := bufio.NewScanner(file)
	scanner.Scan()
	text := scanner.Text()

	countCh := make(chan int)
	longestCh := make(chan string)

	go countWords(text, countCh)
	go findLongestWord(text, longestCh)
	file.Close()
	//waitgroup посмотреть , mutex
	//Получение данных из канала
	min := <-minCh //главная горутина меин блокирется здесь и ждет пока в канал не придет значение
	max := <-maxCh // пока не получили предыдущее ждем
	count := <-countCh
	longest := <-longestCh

	fmt.Println("\n-----------")
	fmt.Println("Массив ", arr)
	fmt.Println("Мин ", min)
	fmt.Println("Макс ", max)
	fmt.Println("Текст ", text)
	fmt.Println("Колво слов ", count)
	fmt.Println("Самое длинное слово ", longest)
}
