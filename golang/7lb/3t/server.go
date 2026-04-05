package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/websocket" //библиотека то есть пакет реализует WebSocket-протокол
)

// апгрейдер
var upgrader = websocket.Upgrader{ //upgrader это объект который превращает HTTP-соединение в WebSocket-соединение
	CheckOrigin: func(r *http.Request) bool { return true }, // с любых адресов разрешаем подключение
}

// множество подключённых клиентов где ключ это соединение с клиентом а значение просто true
var clients = make(map[*websocket.Conn]bool)

// для рассылки сообщений по горутинам
var broadcast = make(chan string) //канал Go (chan string) для передачи сообщений между горутинами
// один клиент что-то отправляет его сообщение попадает сюда а другая горутина раздаёт его всем

func main() {
	// маршрут для WebSocket-подключений
	http.HandleFunc("/ws", handleConnections) // обработчик маршрута /ws то есть туда будут подключаться клиенты
	go handleMessages()                       //запускает горутину которая слушает канал broadcast и рассылает всем клиентам сообщения

	//запуск HTTP-сервера
	fmt.Println("WebSocket сервер запущен на :8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("Ошибка сервера:", err)
	}
}

// вызывается при обращении клиента к /ws
func handleConnections(w http.ResponseWriter, r *http.Request) {

	ws, err := upgrader.Upgrade(w, r, nil) //переделываем HTTP-запрос в WebSocket
	if err != nil {
		log.Println("Ошибка апгрейда:", err)
		return
	}
	defer ws.Close()

	// обавляем соединение с клиентом
	clients[ws] = true
	log.Println("Клиент подключен")

	// Читаем сообщение от клиента
	for {
		_, msg, err := ws.ReadMessage() //ws.ReadMessage() читает отправленнон клиентом
		if err != nil {                 //если клиент отключился то
			log.Println("Клиент отключился:", err)
			delete(clients, ws) //удаляем его из множества
			break
		}
		// отправка текста сообщения в канал broadcast
		broadcast <- string(msg)
	}
}

func handleMessages() {
	for {
		// получаем сообщение
		msg := <-broadcast
		// рассылаем всем клиентам
		for client := range clients {
			err := client.WriteMessage(websocket.TextMessage, []byte(msg)) //client.WriteMessage() отправляет сообщение по WebSocket
			if err != nil {
				log.Println("Ошибка отправки:", err)
				client.Close()
				delete(clients, client)
			}
		}
	}
}
