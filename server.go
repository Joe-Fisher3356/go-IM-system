package main

import (
	"fmt"
	"net"
)

type Server struct {
	Ip   string
	Port int
}

// Initialize a server
func NewServer(ip string, port int) *Server {
	server := &Server{
		Ip:   ip,
		Port: port,
	}
	return server
}


func (this *Server)Handler(conn net.Conn){
	
    defer conn.Close()
	// handle something in current connection
	conn.Write([]byte("Hello from Go Server!\n"))
  
	fmt.Println("Connection established with:", conn.RemoteAddr().String())
}


// Start the server
func (this *Server) Start() {
	// socket listen
	listener, err := net.Listen("tcp",fmt.Sprintf("%s:%d",this.Ip,this.Port))
	if err != nil {
		fmt.Println("net.Listen err:", err)
		return
	}

	//close listen socket
	defer listener.Close()


	for {
		// accept
		conn,err := listener.Accept()
		if err != nil {
			fmt.Println("listener.Accept err:", err)
			continue
		}

		// do handler
		go this.Handler(conn)
	}


	
}


