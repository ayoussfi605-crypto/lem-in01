package main

import (
	"fmt"
	"lemin/helper"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run . <filename>")
		return
	}
	helper.Parsfile(os.Args[1])
}
