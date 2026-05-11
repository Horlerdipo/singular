package server

import (
	"fmt"
	"io"
	"log"
	"net"
	"sync"
)

var ConnectedCLients = 0
var waitGroup sync.WaitGroup

func readCommand(conn net.Conn) (string, error) {
	buffer := make([]byte, 512)
	n, err := conn.Read(buffer[:])
	if err != nil {
		return "", err
	}

	return string(buffer[:n]), nil
}

func respondToClient(conn net.Conn, command string) error {
	_, err := conn.Write([]byte(command))
	return err
}

func TcpEchoServer(host string, port int) {

	server, err := net.Listen("tcp", fmt.Sprintf("%s:%d", host, port))

	if err != nil {
		log.Printf("failed to start tcp server: %s", err.Error())
		return
	}

	for {

		conn, err := server.Accept()
		if err != nil {
			log.Printf("failed to accept connection: %s", err.Error())
			break
		}

		ConnectedCLients++
		defer conn.Close()
		log.Printf("A new client %s connected, total clients: %d", conn.RemoteAddr(), ConnectedCLients)

		waitGroup.Add(1)
		go handleNewClients(conn, &waitGroup)
	}
	waitGroup.Wait()
}

func handleNewClients(conn net.Conn, waitGroup *sync.WaitGroup) {
	defer waitGroup.Done()
	for {
		command, err := readCommand(conn)
		if err != nil {
			conn.Close()
			ConnectedCLients--
			log.Printf("client disconnected: %s, total clients: %d", conn.RemoteAddr(), ConnectedCLients)
			if err == io.EOF {
				waitGroup.Done()
				break
			}
		}
		log.Printf("received command: %s", command)
		err = respondToClient(conn, command)
		if err != nil {
			log.Printf("failed to respond to client: %s", err.Error())
		}
	}
}
