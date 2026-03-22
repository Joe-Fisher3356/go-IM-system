package main

import (
	"fmt"
	"io"
	"net"
	"sync"
)

type Server struct {
	Ip   string
	Port int

	// map with userName : *User
	OnlineMap map[string]*User
	mapLock   sync.RWMutex

	// server broadcast channel
	Message chan string
}

// Initialize a server
func NewServer(ip string, port int) *Server {
	server := &Server{
		Ip:        ip,
		Port:      port,
		OnlineMap: make(map[string]*User),
		Message:   make(chan string),
	}
	return server
}

// Goroutine: Listening on Server Message, dispatch to all online  users
func (this *Server) ListenMessage() {
	for {
		msg := <-this.Message

		// send msg to all online users
		this.mapLock.Lock()
		for _, onlineUser := range this.OnlineMap {
			onlineUser.C <- msg
		}
		this.mapLock.Unlock()
	}
}

func (this *Server) Broadcast(user *User, msg string) {
	sendMsg := "[" + user.Addr + "]" + user.Name + ":" + msg

	// msg is sent to Message and then dispatch to  users
	this.Message <- sendMsg

}

// establish connection and user is online
func (this *Server) Handler(conn net.Conn) {

	defer conn.Close()

	user := NewUser(conn, this)

	// handle user online business
	user.Online()

	// receive client message
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := conn.Read(buf)

			// If n is 0, it means the client has closed the connection
			if n == 0 {
				// handle user offline business
				user.Offline()
				return
			}

			if err != nil && err != io.EOF {
				fmt.Println("Conn read err: ", err)
				return
			}

			// extract message , remove "\n"
			msg := string(buf[:n-1])

			// handle user message business
			user.DoMessage(msg)
		}

	}()

	// It blocks the current Goroutine indefinitely.
	select {}

}

// Start the server
func (this *Server) Start() {
	// socket listen
	listener, err := net.Listen("tcp", fmt.Sprintf("%s:%d", this.Ip, this.Port))
	if err != nil {
		fmt.Println("net.Listen err:", err)
		return
	}

	//close listen socket
	defer listener.Close()

	//Start listening on Message
	go this.ListenMessage()

	for {
		// accept
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("listener.Accept err:", err)
			continue
		}

		// do handler
		go this.Handler(conn)
	}

}
