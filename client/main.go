package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	conn, err := net.Dial("tcp", "82.40.38.98:1337")
	if err != nil {
		log.Fatalf("Dial error %v", err)
	}

	defer conn.Close()

	fmt.Println("Connection on 82.40.38.98:1337 accept")

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("Enter your massage")

		inputText, err := reader.ReadString('\n')
		if err != nil {
			log.Fatalf("Input massage error %v", err)
		}

		_, err = conn.Write([]byte(inputText))
		if err != nil {
			log.Fatalf("Send massage to server error %v", err)
		}

		buffer := make([]byte, 1024)

		outputText, err := conn.Read(buffer)
		if err != nil {
			log.Fatalf("Output error from server error %v", err)
		}

		fmt.Println("Server answer:", string(buffer[:outputText]))

	}
}
