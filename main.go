package main

import (
	ft "ascii-art-web/functions"
	"fmt"
	"log"
	"net/http"
)

func main() {
	fileServer := http.FileServer(http.Dir("./statics"))
	http.Handle("/statics/", http.StripPrefix("/statics/", fileServer))
	http.HandleFunc("/", ft.Handler)
	fmt.Println("Starting sever on localhost port http://localhost:8000")
	if err := http.ListenAndServe(":8000", nil); err != nil {
		log.Fatal(err)
	}
}
