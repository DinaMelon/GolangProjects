package main

import (
	"bufio"
	"fmt"
	"log"
	"os"

	"github.com/gorilla/websocket"
)

func main() {
	// подключаемся к серверу
	//если всё ок то получаем объект conn через который будем отправлять и получать сообщения
	conn, _, err := websocket.DefaultDialer.Dial("ws://localhost:8080/ws", nil) //Dial() устанавливает соединение с WebSocket-сервером
	if err != nil {
		log.Fatal("Ошибка подключения:", err)
	}
	defer conn.Close()

	// получаем входные данные пользователя
	go func() {
		scanner := bufio.NewScanner(os.Stdin)
		for {
			fmt.Print("Введите сообщение: ")
			scanner.Scan()
			msg := scanner.Text()
			if msg == "/exit" { //при вводе /exit клиент завершает соединение
				fmt.Println("Выход...")
				conn.Close()
				os.Exit(0)
			}
			conn.WriteMessage(websocket.TextMessage, []byte(msg)) //WriteMessage() отправляет сообщение на сервер
		}
	}()

	// читаем сообщения от сервера
	for {
		_, msg, err := conn.ReadMessage() //ReadMessage() ждёт новые сообщения от сервера
		if err != nil {
			log.Println("Соединение закрыто:", err)
			return
		}
		fmt.Printf("Новое сообщение: %s\n", string(msg)) //как только приходит выводим на экран
	}
}
