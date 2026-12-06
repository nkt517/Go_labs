package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
)

// ==========================================
// ЗАДАНИЯ 1 и 3: TCP-сервер
// ==========================================
func handleTCPConn(conn net.Conn, wg *sync.WaitGroup) {
	defer wg.Done()
	defer conn.Close()
	addr := conn.RemoteAddr().String()
	log.Printf("[TCP] Подключён клиент: %s", addr)

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		msg := scanner.Text()
		log.Printf("[TCP] Сообщение от %s: %s", addr, msg)

		// Задание 1: ответ с подтверждением
		reply := fmt.Sprintf("Сервер принял: %s\n", msg)
		if _, err := conn.Write([]byte(reply)); err != nil {
			log.Printf("[TCP] Ошибка записи клиенту %s: %v", addr, err)
			return
		}
	}
	log.Printf("[TCP] Клиент %s отключился", addr)
}

func runTCPServer(addr string) {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("Не удалось запустить TCP-сервер: %v", err)
	}
	log.Printf("[TCP] Сервер слушает %s", addr)

	var wg sync.WaitGroup
	ctx, cancel := context.WithCancel(context.Background())

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				select {
				case <-ctx.Done():
					return // graceful shutdown
				default:
					log.Printf("[TCP] Ошибка Accept: %v", err)
					continue
				}
			}
			wg.Add(1)
			go handleTCPConn(conn, &wg) // Асинхронная обработка (Задание 3)
		}
	}()

	<-sig
	log.Println("[TCP] Получен сигнал завершения, закрываем сервер...")
	cancel()
	listener.Close()
	wg.Wait()
	log.Println("[TCP] Сервер корректно остановлен")
}

// ==========================================
// ЗАДАНИЕ 2: TCP-клиент
// ==========================================
func runTCPClient(addr string) {
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		log.Fatalf("[TCP-Клиент] Не удалось подключиться: %v", err)
	}
	defer conn.Close()

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("[TCP-Клиент] Введите сообщение: ")
	msg, _ := reader.ReadString('\n')
	msg = strings.TrimSpace(msg)

	_, err = conn.Write([]byte(msg + "\n"))
	if err != nil {
		log.Fatalf("[TCP-Клиент] Ошибка отправки: %v", err)
	}

	reply, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		log.Fatalf("[TCP-Клиент] Ошибка чтения ответа: %v", err)
	}
	fmt.Printf("[TCP-Клиент] Ответ сервера: %s", reply)
}

// ==========================================
// ЗАДАНИЯ 4 и 5: HTTP-сервер, маршрутизация, middleware
// ==========================================
func helloHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Только GET", http.StatusMethodNotAllowed)
		return
	}
	w.Write([]byte("Привет, мир!"))
}

func dataHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Только POST", http.StatusMethodNotAllowed)
		return
	}
	var payload map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Неверный JSON", http.StatusBadRequest)
		return
	}
	log.Printf("[HTTP] Получен JSON: %v", payload)
	w.Write([]byte("Данные приняты\n"))
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("[HTTP] %s %s — время выполнения: %v", r.Method, r.URL.Path, time.Since(start))
	})
}

// ==========================================
// ЗАДАНИЕ 6: WebSocket чат
// ==========================================
var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type WsClient struct {
	conn *websocket.Conn
	name string
	send chan string
}

type WsHub struct {
	clients    map[*WsClient]bool
	broadcast  chan string
	register   chan *WsClient
	unregister chan *WsClient
	mu         sync.Mutex
}

func NewWsHub() *WsHub {
	return &WsHub{
		clients:    make(map[*WsClient]bool),
		broadcast:  make(chan string),
		register:   make(chan *WsClient),
		unregister: make(chan *WsClient),
	}
}

func (h *WsHub) Run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			h.mu.Unlock()
			log.Printf("[WS] Клиент %s подключился", client.name)
			h.broadcast <- fmt.Sprintf("--- %s присоединился к чату ---", client.name)

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
			h.mu.Unlock()
			log.Printf("[WS] Клиент %s отключился", client.name)
			h.broadcast <- fmt.Sprintf("--- %s покинул чат ---", client.name)

		case msg := <-h.broadcast:
			h.mu.Lock()
			for client := range h.clients {
				select {
				case client.send <- msg:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
			h.mu.Unlock()
		}
	}
}

func wsHandler(hub *WsHub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Println("[WS] Ошибка Upgrade:", err)
			return
		}

		// Читаем первое сообщение (имя)
		_, msg, err := conn.ReadMessage()
		if err != nil {
			conn.Close()
			return
		}
		name := strings.TrimSpace(string(msg))
		if name == "" {
			conn.Close()
			return
		}

		client := &WsClient{
			conn: conn,
			name: name,
			send: make(chan string, 256),
		}
		hub.register <- client

		// Запись сообщений клиенту
		go func() {
			defer func() {
				hub.unregister <- client
				conn.Close()
			}()
			for msg := range client.send {
				if err := conn.WriteMessage(websocket.TextMessage, []byte(msg)); err != nil {
					break
				}
			}
		}()

		// Чтение сообщений от клиента
		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				break
			}
			text := string(msg)
			log.Printf("[WS] Сообщение от %s: %s", name, text)
			hub.broadcast <- fmt.Sprintf("%s: %s", name, text)
		}
	}
}

// ==========================================
// Главная функция
// ==========================================
func main() {
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	if len(os.Args) < 2 {
		fmt.Println("Использование: go run . <режим>")
		fmt.Println("Режимы: tcp-server, tcp-client, http-server, ws-chat")
		return
	}

	mode := os.Args[1]
	switch mode {
	case "tcp-server":
		runTCPServer("127.0.0.1:9090")
	case "tcp-client":
		runTCPClient("127.0.0.1:9090")
	case "http-server":
		mux := http.NewServeMux()
		mux.HandleFunc("/hello", helloHandler)
		mux.HandleFunc("/data", dataHandler)
		log.Println("[HTTP] Сервер слушает :8080")
		http.ListenAndServe(":8080", loggingMiddleware(mux))

	case "ws-chat":
		hub := NewWsHub()
		go hub.Run()

		// HTML-страница прямо в коде (никаких внешних файлов не нужно)
		chatHTML := `<!DOCTYPE html>
<html lang="ru">
<head>
<meta charset="utf-8">
<title>WebSocket Чат</title>
<style>
  body { font-family: sans-serif; max-width: 640px; margin: 1rem auto; }
  #log { white-space: pre-wrap; border: 1px solid #ccc; padding: 0.5rem; height: 300px; overflow-y: auto; background: #f9f9f9; }
  form { display: flex; gap: 0.5rem; margin-top: 0.5rem; }
  input { flex: 1; padding: 0.3rem; }
</style>
</head>
<body>
<h2>Чат</h2>
<div id="log"></div>
<form id="join">
  <input name="name" placeholder="Ваше имя" required>
  <button>Подключиться</button>
</form>
<form id="send" hidden>
  <input name="msg" placeholder="Сообщение..." autocomplete="off">
  <button>Отправить</button>
</form>
<script>
  let ws;
  const log = document.getElementById('log');
  function append(text) {
    const div = document.createElement('div');
    div.textContent = text;
    log.append(div);
    log.scrollTop = log.scrollHeight;
  }
  document.getElementById('join').onsubmit = (e) => {
    e.preventDefault();
    const name = e.target.name.value.trim();
    if (!name) return;
    const proto = location.protocol === 'https:' ? 'wss:' : 'ws:';
    ws = new WebSocket(proto + '//' + location.host + '/ws');
    ws.onopen = () => {
      ws.send(name);
      document.getElementById('send').hidden = false;
      e.target.hidden = true;
      append('Вы вошли в чат как ' + name);
    };
    ws.onmessage = (ev) => append(ev.data);
    ws.onclose = () => append('— соединение закрыто —');
  };
  document.getElementById('send').onsubmit = (e) => {
    e.preventDefault();
    const msg = e.target.msg.value.trim();
    if (msg && ws && ws.readyState === WebSocket.OPEN) { ws.send(msg); }
    e.target.msg.value = '';
  };
</script>
</body>
</html>`

		mux := http.NewServeMux()
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write([]byte(chatHTML))
		})
		mux.HandleFunc("/ws", wsHandler(hub))

		log.Println("[HTTP/WS] Чат-сервер слушает :8080")
		log.Println("Откройте http://localhost:8080/ в браузере")
		http.ListenAndServe(":8080", loggingMiddleware(mux))

	default:
		log.Fatalf("Неизвестный режим: %s", mode)
	}
}
