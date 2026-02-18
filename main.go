package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	args := os.Args
	if len(args) < 1 {
		log.Fatal("arguments can not be empty")
	}
	f := args[1]
	_, err := os.Stat(f)
	if err != nil {
		log.Fatalf("error reading %s %v", f, err)
	}

	dir, err := os.Getwd()
	if err != nil {
		log.Fatalf("Error getting working directory %v", err)
	}
	fmt.Printf("%s/%s\n", dir, f)

}
