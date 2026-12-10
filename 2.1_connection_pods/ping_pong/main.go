package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
)

func getFilePaht() string {

	filePath := os.Getenv("PING_PONG_LOG_PATH")
	if filePath == "" {
		filePath = "./ping-pong.txt"
	}
	return filePath
}

func pingPongHandler(w http.ResponseWriter, r *http.Request) {
	filePath := getFilePaht()
	counter := persistPingPongCount(filePath)
	fmt.Fprintf(w, "pong %d\n", counter)
}

func pingsHandler(w http.ResponseWriter, r *http.Request) {
	filePath := getFilePaht()
	content, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Fprintf(w, "Error: %v\n", err)
	}
	log.Printf(string(content))
	fmt.Fprintf(w, string(content))
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "6969"
	}

	http.HandleFunc("/pingpong", pingPongHandler)
	http.HandleFunc("/pings", pingsHandler)

	log.Printf("Server started in port %s\n", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		panic(err)
	}
}

func persistPingPongCount(filePath string) int {
	file, err := os.OpenFile(filePath, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		log.Fatalf("Cannot open file %v\n", err)
	}
	defer file.Close()

	buffer := make([]byte, 1024)
	n, err := file.Read(buffer)

	count := 0
	content := strings.TrimSpace(string(buffer[:n]))
	if content != "" {
		count, err = strconv.Atoi(content)
		if err != nil {
			log.Fatalf("Invalid number in file: %v\n", err)
		}
	}

	count++

	file.Truncate(0)
	file.Seek(0, io.SeekStart)

	bytesWritten, err := file.WriteString(strconv.Itoa(count))
	if err != nil {
		log.Fatalf("Failed to write to file: %v", err)
	}
	log.Printf("Successfully appended %d bytes to the file!", bytesWritten)
	return count
}
