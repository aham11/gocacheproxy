package main

import (
	"log"
	"net/http"

	"github.com/aham11/gocacheproxy/internal/cache"
	"github.com/aham11/gocacheproxy/internal/proxy"
)

func main() {
	c := cache.NewMemory()
	h := proxy.NewHandler(c)
	log.Println("server listening on : 8082")
	log.Fatal(http.ListenAndServe(":8082", h))
}
