package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"
	"time"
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

func resolveTargetAddress(request *http.Request) (string, error) {
	hostName := request.URL.Hostname()
	if hostName == "" {
		return "", fmt.Errorf("hostname is empty")
	}

	port := request.URL.Port()

	scheme := request.URL.Scheme
	var defaultPort string

	switch scheme {
	case "http":
		defaultPort = "80"
	default:
		return "", fmt.Errorf("unsupported scheme: %s", scheme)
	}

	if port == "" {
		port = defaultPort
	}

	targetAddr := net.JoinHostPort(hostName, port)
	return targetAddr, nil
}

func handleConnection(conn net.Conn) {
	clientAddr := conn.RemoteAddr().String()

	fmt.Printf("[INFO] Client connected: %s\n", clientAddr)

	// TODO: Create buffered reader
	reader := bufio.NewReader(conn)

	// TODO: Parse HTTP request
	request, err := http.ReadRequest(reader)
	if err != nil {
		fmt.Printf("[ERROR] %v", err)
		conn.Close()
		return
	}

	// TODO: Print request information
	fmt.Printf("[INFO] Request data:\n")
	fmt.Printf("\tmethod = %s\n", request.Method)
	fmt.Printf("\thost = %s\n", request.Host)
	fmt.Printf("\tURL scheme = %s\n", request.URL.Scheme)
	fmt.Printf("\tURL path = %s\n", request.URL.Path)
	fmt.Printf("\tURL raw query = %s\n", request.URL.RawQuery)
	fmt.Printf("\tproto = %s\n", request.Proto)
	fmt.Printf("\tContent Lenght = %d\n", request.ContentLength)

	targetAddr, err := resolveTargetAddress(request)
	if err != nil {
		fmt.Printf("[ERROR] %v", err)
		conn.Close()
		return
	}

	fmt.Printf("[INFO] Target address: %s\n", targetAddr)

	targetConn, err := net.DialTimeout(
		"tcp",
		targetAddr,
		5*time.Second,
	)
	if err != nil {
		fmt.Printf("[ERROR] unsuccesful connection to target server %v", err)
		conn.Close()
		return
	}
	fmt.Printf("[INFO] successfull connection to %s", targetAddr)

	// TODO: Close connection
	targetConn.Close()
	conn.Close()
	fmt.Printf("[INFO] Connection closed")
}

func handleConnectionTCP(conn net.Conn) {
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
