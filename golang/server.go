package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"net"
	"strings"
	"time"
)

func main() {
	quotes := []string{
		"Не откладывай на завтра то, что можно сделать сегодня",
		"Делу время, потехе - час",
		"Никогда не сомневайся в себе",
		"Счастье приходит к тому, кто умеет ждать",
		"Каждый день - это новый шанс",
	}
	//listener значение типа net.Listener это интерфейс
	listener, err := net.Listen("tcp", ":8080") // открываем TCP-сокет на порту 8080
	if err != nil {                             //
		fmt.Println("Ошибка запуска сервера:", err)
		return
	}
	defer listener.Close()

	fmt.Println("Сервер запущен на порту 8080...")
	// генератор случайных чисел
	rand.Seed(time.Now().UnixNano()) //time.Now().UnixNano() возвращает текущее время в наносекундах
	//  и записывает его как seed

	// бесконечный цикл ждём клиент
	for {
		conn, err := listener.Accept() // клиент подключился
		if err != nil {
			fmt.Println("Ошибка при подключении:", err)
			continue
		} // для каждого клиента запускаем отдельную горутину
		go handleConnection(conn, quotes)
	}
}

// обработка конкретного клиента
func handleConnection(conn net.Conn, quotes []string) {
	defer conn.Close()
	reader := bufio.NewReader(conn) // будем читать то что клиент вводит

	for {
		// ждём команду от клиента
		cmd, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Клиент отключился")
			return
		}

		cmd = strings.TrimSpace(cmd) // убираем пробелы и \n
		// команда
		switch cmd {
		case "get": //просим цитату
			msg := quotes[rand.Intn(len(quotes))]
			conn.Write([]byte(msg + "\n"))
			fmt.Println("Отправлено клиенту:", msg)
		case "q": //выход
			conn.Write([]byte("До свидания!\n"))
			fmt.Println("Клиент завершил сессию")
			return
		default:
			conn.Write([]byte("Неизвестная команда. Используйте: get, q\n"))
		}
	}
}
