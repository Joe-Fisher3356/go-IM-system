package main

import (
	"net"
	"strings"
)

type User struct {
	Name   string
	Addr   string
	C      chan string
	conn   net.Conn
	server *Server
}

func NewUser(conn net.Conn, server *Server) *User {
	userAddr := conn.RemoteAddr().String()

	user := &User{
		Name:   userAddr,
		Addr:   userAddr,
		C:      make(chan string),
		conn:   conn,
		server: server,
	}

	//start listening on current user channel
	go user.ListenMessage()

	return user
}

// Listen to current user channel, and send message to client
func (this *User) ListenMessage() {
	for {
		msg := <-this.C

		this.conn.Write([]byte(msg + "\n"))
	}
}

func (this *User) Online() {
	// user is online, add new user into OnlineMap
	this.server.mapLock.Lock()
	this.server.OnlineMap[this.Name] = this
	this.server.mapLock.Unlock()

	// broadcast  user is online notification
	this.server.Broadcast(this, " Is online")
}

func (this *User) Offline() {

	this.server.mapLock.Lock()
	delete(this.server.OnlineMap, this.Name)
	this.server.mapLock.Unlock()

	this.server.Broadcast(this, " Is Offline")
}

// Send message to client of current user
func (this *User) SendMsg(msg string) {
	this.conn.Write([]byte(msg))
}

func (this *User) DoMessage(msg string) {
	if msg == "who" {
		// get online user list
		this.server.mapLock.Lock()

		for _, user := range this.server.OnlineMap {
			onlineMsg := "[" + user.Addr + "]" + user.Name + " is online\n"
			this.SendMsg(onlineMsg)
		}
		this.server.mapLock.Unlock()

	} else if len(msg) > 7 && msg[:7] == "rename|" {
		// format:  rename|newName
		newName := strings.Split(msg, "|")[1]

		// Update user name
		// First check if new name exists
		_, ok := this.server.OnlineMap[newName]
		if ok {
			this.SendMsg("The new user name is already being used\n")
		} else {
			this.server.mapLock.Lock()
			// delete the old key value
			delete(this.server.OnlineMap, this.Name)
			// insert the new key value
			this.server.OnlineMap[newName] = this
			this.server.mapLock.Unlock()
			// also update new name in User
			this.Name = newName
			this.SendMsg("You have changed user name: " + this.Name + "\n")
		}
	} else if len(msg) > 4 && msg[:3] == "to|" {
		// format: to|user.Name|message

		// 1.Get another user name
		remoteName := strings.Split(msg, "|")[1]

		if remoteName == "" {
			this.SendMsg("Message format is incorrect, please use 'to|username|message'\n")
			return
		}

		// 2.Get User by user.Name
		remoteUser, ok := this.server.OnlineMap[remoteName]
		if !ok {
			this.SendMsg("This user does not exist\n")
			return
		}

		// 3.Get message content and send it to another user
		content := strings.Split(msg, "|")[2]
		if content == "" {
			this.SendMsg("No content, please retry with 'to|username|message'\n")
			return
		}
		newMsg := "[" + this.Name + "]" + " said: " + content
		remoteUser.SendMsg(newMsg)
	} else {
		this.server.Broadcast(this, msg)
	}

}
