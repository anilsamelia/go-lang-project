package main

import (
	"fmt"

	"example.com/multi-module-app/logger"
)

func init() {
	fmt.Println("Init main...")
}

func destroy() {
	fmt.Print("Destroy")

}

func main() {
	fmt.Println("Server starting...")
	logger.Log("Server started successfully")
	logger.Log("Server started successfully 2")
}
