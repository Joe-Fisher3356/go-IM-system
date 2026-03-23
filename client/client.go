package main

import (
	"flag"
	"fmt"
	"io"
	"net"
	"os"
)

type Client struct {
	ServerIp   string
	ServerPort int
	// set by rename
	Name string
	// set after connection established
	conn net.Conn
	// current mode of client
	flag int
}

func NewClient(serverIp string, serverPort int) *Client {
	//create client instance
	client := &Client{
		ServerIp:   serverIp,
		ServerPort: serverPort,
		flag:       999,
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

func (client *Client) UpdateName() bool {
	fmt.Println(">>>>>>>>Please input a new name")
	fmt.Scan(&client.Name)

	sendMsg := "rename|" + client.Name + "\n"

	_, err := client.conn.Write([]byte(sendMsg))
	if err != nil {
		fmt.Println("UpdateName, conn.Write err:", err)
		return false
	}

	return true
}

func (client *Client) menu() bool {
	var flag int
	fmt.Println("1. Public chat")
	fmt.Println("2. Private chat")
	fmt.Println("3. Rename current user")
	fmt.Println("0. Exit")

	fmt.Scanln(&flag)

	if flag >= 0 && flag <= 3 {
		client.flag = flag
		return true
	} else {
		fmt.Println(">>>>>>>> Input error, please re-input number range from 0 to 3")
		return false
	}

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

func (client *Client) Run() {
	// run client loop if not exit
	// when flag==0 stop this loop
	for client.flag != 0 {
		// show menu if the input is not in [0,1,2,3]
		for !client.menu() {

		}
		// handle different business for different mode
		switch client.flag {
		case 1:
			// public chat
			client.PublicChat()
		case 2:
			// private chat
			client.PrivateChat()
		case 3:
			// rename
			client.UpdateName()
		case 0:
			// exit
			fmt.Println("Exit")
		}

	}
}

// handle message from server side
func (client *Client) DealResponse() {
	io.Copy(os.Stdout, client.conn)

	// for {
	// 	buf := make([]byte, 4096)
	// 	client.conn.Read(buf)
	// 	fmt.Println(buf)
	// }

}

func (client *Client) getOnlineUsers() {
	sendMsg := "who\n"
	_, err := client.conn.Write([]byte(sendMsg))
	if err != nil {
		fmt.Println("getOnlineUsers, conn.Write err:", err)
		return
	}
}

func (client *Client) PrivateChat() {
	var remoteName string
	var chatMsg string
	//get all online users
	client.getOnlineUsers()
	//select target user
	fmt.Println(">>>>>>>>Please enter the username of the person you want to chat with, exit to quit ")
	fmt.Scanln(&remoteName)

	for remoteName != "exit" {
		fmt.Println(">>>>>>>>Please enter your message, exit to quit ")
		fmt.Scanln(&chatMsg)

		for chatMsg != "exit" {
			//send msg to server side if the msg is not empty
			if len(chatMsg) != 0 {
				sendMsg := "to|" + remoteName + "|" + chatMsg + "\n\n"
				_, err := client.conn.Write([]byte(sendMsg))
				if err != nil {
					fmt.Println("PrivateChat, conn.Write err:", err)
					break
				}
			}
			chatMsg = ""
			fmt.Println(">>>>>>>>Please enter your message, exit to quit ")
			fmt.Scanln(&chatMsg)
		}

		client.getOnlineUsers()
		fmt.Println(">>>>>>>>Please enter the username of the person you want to chat with, exit to quit ")
		fmt.Scanln(&remoteName)

	}

}

func (client *Client) PublicChat() {
	//Prompt user to enter information
	var chatMsg string
	fmt.Println("Please enter your message, exit to quit")
	fmt.Scanln(&chatMsg)

	for chatMsg != "exit" {
		//send msg to server side if the msg is not empty
		if len(chatMsg) != 0 {
			sendMsg := chatMsg + "\n"
			_, err := client.conn.Write([]byte(sendMsg))
			if err != nil {
				fmt.Println("PublicChat, conn.Write err:", err)
				break
			}
		}
		chatMsg = ""
		fmt.Println("Please enter your message, exit to quit")
		fmt.Scanln(&chatMsg)

	}

}

func main() {
	flag.Parse()

	client := NewClient(serverIp, serverPort)
	if client == nil {
		fmt.Println(">>>>>>>> Failed to connect to server")
		return
	}
	fmt.Println(">>>>>>>> Connected to server")

	// Create a goroutine to handle server messages
	go client.DealResponse()

	// client business
	client.Run()
}
