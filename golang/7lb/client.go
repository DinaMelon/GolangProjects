package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

func main() {
	conn, err := net.Dial("tcp", "localhost:8080") // подключаемся к серверу
	if err != nil {
		fmt.Println("Ошибка подключения:", err)
		return
	}
	defer conn.Close()

	fmt.Println("Подключено к серверу. Команды: get, q")

	serverReader := bufio.NewReader(conn)   // Reader для чтения ответов от сервера
	userReader := bufio.NewReader(os.Stdin) //  для чтения ввода клиента

	for {
		fmt.Print("Введите команду: ")
		text, _ := userReader.ReadString('\n') // читаем команду
		text = strings.TrimSpace(text)

		// отправляем команду серверу
		_, err := conn.Write([]byte(text + "\n")) //конвертируем строку в срез байт тк
		// Conn.Write  принимает байт а не стринг
		if err != nil {
			fmt.Println("Ошибка отправки:", err)
			return
		}

		// олучаем ответ
		response, err := serverReader.ReadString('\n')
		if err != nil {
			fmt.Println("Сервер закрыл соединение")
			return
		}

		fmt.Println("Ответ:", strings.TrimSpace(response))

		if text == "q" {
			break
		}
	}
}
