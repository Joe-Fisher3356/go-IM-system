package main

import (
	"flag"
	"fmt"
	"net"
	"time"
)

type Client struct {
	ServerIp   string
	ServerPort int
	// set by rename
	Name string
	// set after connection established
	conn net.Conn
}

func NewClient(serverIp string, serverPort int) *Client {
	//create client instance
	client := &Client{
		ServerIp:   serverIp,
		ServerPort: serverPort,
	}

	// connect to server
	conn, err := net.Dial("tcp", fmt.Sprintf("%s:%d", serverIp, serverPort))
	if err != nil {
		fmt.Println("net.Dial err:", err)
		return nil
	}

	client.conn = conn

	// return client instance
	return client

}

var serverIp = "127.0.0.1"
var serverPort = 8888

// init run before main
// Set 2 command line parameters
// go run ./client -ip=127.0.0.1 -port=8888
func init() {
	flag.StringVar(&serverIp, "ip", "127.0.0.1", "Set server ip(Default 127.0.0.1)")
	flag.IntVar(&serverPort, "port", 8888, "Set server port(Default 8888)")
}

func main() {
	flag.Parse()

	client := NewClient(serverIp, serverPort)
	if client == nil {
		fmt.Println(">>>>>>>> Failed to connect to server")
		return
	}
	fmt.Println(">>>>>>>> Connected to server")

	go func() {
		for {
			time.Sleep(time.Second)
		}
	}()

	// client business
	select {}
}
