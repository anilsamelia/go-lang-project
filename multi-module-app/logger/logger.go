package logger

import "fmt"

func init() {
	fmt.Println("Logger init")
}

func Log(message string) {
	fmt.Println("LOG:", message)
}
