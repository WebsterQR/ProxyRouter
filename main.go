package main

import (
	"fmt"
	"io"
	"net"
	"sync"
)

func forwardData(source net.Conn, target net.Conn) {
	sourceAddr := source.RemoteAddr().String()
	targetAddr := target.RemoteAddr().String()
	buffer := make([]byte, 4096)

	for {
		sourceBytesRead, readErr := source.Read(buffer)
		if sourceBytesRead > 0 {
			data := buffer[:sourceBytesRead]
			fmt.Printf("[INFO] Received from sourse [%s] %s\n", sourceAddr, data)

			// WriteToTarget
			_, writeErr := target.Write(data)
			if writeErr != nil {
				fmt.Printf("[ERROR] Writing to [%s] %v\n", targetAddr, writeErr)
				return
			}
			fmt.Printf("[INFO] Write to [%s] %s", targetAddr, string(data))
		}
		if readErr != nil {
			if readErr == io.EOF {
				return
			}
			fmt.Printf("[ERROR] Reading from [%s] %v\n", sourceAddr, readErr)
			return
		}
	}
}

func handleConnection(conn net.Conn) {
	clientAddr := conn.RemoteAddr().String()
	targetAddr := "127.0.0.1:9999"

	// Open connection for the target server
	targetConn, err := net.Dial("tcp", targetAddr)
	if err != nil {
		fmt.Printf("[ERROR][%s] Error during open output connection %v\n", targetAddr, err)
		conn.Close()
		return
	}

	closeConnections := func() {
		conn.Close()
		targetConn.Close()
	}

	var wg sync.WaitGroup
	var once sync.Once
	wg.Add(2)

	go func() {
		forwardData(conn, targetConn)
		once.Do(closeConnections)
		wg.Done()
	}()

	go func() {
		forwardData(targetConn, conn)
		once.Do(closeConnections)
		wg.Done()
	}()

	wg.Wait()

	fmt.Printf("[INFO][%s] Client disconnected\n", clientAddr)
	fmt.Printf("[INFO][%s] TargetServer disconnected\n", targetAddr)
}

func main() {

	serverAddr := "0.0.0.0:8888"
	listener, err := net.Listen("tcp", serverAddr)

	if err != nil {
		fmt.Println("[ERROR] ", err)
		return
	}
	fmt.Println("[INFO] Server started on ", serverAddr)

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("[ERROR]:", err)
			break
		}
		fmt.Println("[INFO] Client connected: ", conn.RemoteAddr())

		go handleConnection(conn)

	}
	listener.Close()

}
