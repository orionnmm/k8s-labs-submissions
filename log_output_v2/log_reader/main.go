package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
)

const DEFAULT_PATH = "../log.txt"

func main() {
	log.Println("Log reader is running .................")

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		content, err := readFile()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/plain")
		w.Write(content)
		w.Write(fmt.Appendf([]byte("Ping / Pongs"), ": %d", readPingPong()))
	})
	http.ListenAndServe(":6969", nil)

}

func readFile() ([]byte, error) {
	filePath := os.Getenv("LOG_DIR")

	if filePath == "" {
		filePath = DEFAULT_PATH
	}
	return os.ReadFile(filePath)
}

func readPingPong() int {
	filePath := os.Getenv("PING_PONG_LOG_PATH")
	if filePath == "" {
		filePath = "../../ping-pong.txt"
	}

	count := 0
	content, err := os.ReadFile(filePath)
	if err != nil {
		log.Printf("File read operation error: %v\n", err)
		count = 0
	}
	count, err = strconv.Atoi(strings.TrimSpace(string(content)))
	if err != nil {
		log.Printf("String to int convertion error %v\n", err)
		count = 0
	}

	return count
}
