package main

import (
	"log"

	"github.com/afya/afya-api/cmd"
)

func main() {
	if err := cmd.Run(); err != nil {
		log.Fatal(err)
	}
}
