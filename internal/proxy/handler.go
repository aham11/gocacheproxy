package proxy

import (
	"fmt"
	"log"
	"net/http"
)

type Cache interface {
	Get(key string) ([]byte, bool)
	Set(key string, value []byte)
}

type Handler struct {
	cache Cache
}

func NewHandler(cache Cache) *Handler {
	return &Handler{
		cache: cache,
	}
}
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	log.Println("request received:", r.URL.Path)
	key := r.URL.Path
	if value, ok := h.cache.Get(key); ok {
		fmt.Fprintf(w, "CACHE HIT: %s\n", value)
		return
	}
	body := []byte("fake upstream response for" + key)
	h.cache.Set(key, body)
	fmt.Fprintf(w, "CACHE MISS: %s\n", body)
}
