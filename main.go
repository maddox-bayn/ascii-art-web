package main

import (
	ft "ascii-art-web/functions"
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/{$}", ft.Handler)
	http.HandleFunc("/ascii-art", ft.HandleAscii)
	fmt.Println("Starting sever on localhost port :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
