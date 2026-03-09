package main

import (
	"log"
	"net"
)

func main() {
	ln, err := net.Listen("tcp", ":5534")
	if err != nil {
		log.Fatalf("Listen error %v", err)
	}

	defer ln.Close()

	log.Println("Echo server listening on :5534")

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("Accept error: %v", err)
			continue
		}

		go handleProxy(conn)
	}
}

func handleProxy(conn net.Conn) {
	defer conn.Close()

	buffer := make([]byte, 1024)

	for {
		n, err := conn.Read(buffer)
		if err != nil {
			log.Printf("Read error %v", err)
			return
		}
		data := buffer[:n]

		log.Println("Echo received:", string(data))

		_, err = conn.Write(data)
		if err != nil {
			log.Printf("Write error: %v", err)
			return
		}
	}
}
