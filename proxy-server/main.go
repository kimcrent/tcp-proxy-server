package main

import (
	"io"
	"log"
	"net"
	"os"
)

func main() {
	targetAddr := os.Getenv("TARGET_ADDR")
	if targetAddr == "" {
		targetAddr = "127.0.0.1:5534"
	}

	ln, err := net.Listen("tcp", ":1337")
	if err != nil {
		log.Fatalf("Listen port 1337 error %v", err)
	}

	defer ln.Close()

	log.Println("Listen port 1337")

	for {
		clientConn, err := ln.Accept()
		if err != nil {
			log.Printf("Accept error %v", err)
			continue
		}
		go handleProxy(clientConn, targetAddr)
	}
}

func handleProxy(clientConn net.Conn, targetAddr string) {
	defer clientConn.Close()

	targetConn, err := net.Dial("tcp", targetAddr)
	if err != nil {
		log.Printf("Dial error on %s: %v", targetAddr, err)
		return
	}

	defer targetConn.Close()

	log.Printf("New client: %s", clientConn.RemoteAddr())

	go func() {
		_, err := io.Copy(targetConn, clientConn)
		if err != nil {
			log.Printf("client -> target copy error: %v", err)
		}
	}()

	_, err = io.Copy(clientConn, targetConn)
	if err != nil {
		log.Printf("target -> client copy error: %v", err)
	}

}
