package util

import (
	"log"
	"os"
	"strings"
)

func ReadLines(option string, prefix string) []string {
	var path string
	if option == "e" {
		path = prefix + "/example.txt"
	} else {
		path = prefix + "/input.txt"
	}
	data, err := os.ReadFile(path)
	if err != nil {
		log.Panic(err)

	}
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}
