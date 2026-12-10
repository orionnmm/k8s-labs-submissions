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
		w.Write(fmt.Appendf([]byte("Ping / Pongs"), ": %s", fetchPings()))
	})
	http.ListenAndServe(":6979", nil)

}

func fetchPings() string {
	baseUrl := os.Getenv("PING_SVC_URL")
	if baseUrl == "" {
		baseUrl = "http://localhost:6969"
	}

	pingUrl := fmt.Sprintf("%s/pings", baseUrl)
	result, err := http.Get(pingUrl)
	if err != nil {
		return fmt.Sprintf("Error: %v", err)
	}
	defer result.Body.Close()

	var count string
	if _, err := fmt.Fscan(result.Body, &count); err != nil {
		return fmt.Sprintf("Error: %v", err)
	}

	return count
}
func readFile() ([]byte, error) {
	filePath := os.Getenv("LOG_DIR")

	if filePath == "" {
		filePath = DEFAULT_PATH
	}
	return os.ReadFile(filePath)
}

// unused
func readPingPong() int {
	filePath := os.Getenv("PING_PONG_LOG_PATH")
	if filePath == "" {
		filePath = "../ping-pong.txt"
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
