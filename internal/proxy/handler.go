package proxy

import (
	"fmt"
	"io"
	"net/http"

	"github.com/aham11/gocacheproxy/internal/logging"
)

type Cache interface {
	Get(key string) ([]byte, bool)
	Set(key string, value []byte)
}

type Handler struct {
	cache  Cache
	client *http.Client
	target string
}

func NewHandler(cache Cache, target string) *Handler {
	return &Handler{
		cache:  cache,
		client: http.DefaultClient,
		target: target,
	}
}
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	key := r.URL.Path
	logging.Logger.Info("incoming request", "path", r.URL.Path)
	if value, ok := h.cache.Get(key); ok {
		logging.Logger.Info("cache hit", "key", key)
		fmt.Fprintf(w, "CACHE HIT: %s\n", value)
		return
	}
	url := h.target + key
	logging.Logger.Info("cache miss", "key", key)
	logging.Logger.Info("fetching upstream", "url", url)
	resp, err := h.client.Get(url)
	if err != nil {
		http.Error(w, "upstream request failed", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		http.Error(w, "failed to read upstream body", http.StatusInternalServerError)
		return
	}
	h.cache.Set(key, body)
	logging.Logger.Info("response cached", "key", key)
	fmt.Fprintf(w, "CACHE MISS: \n%s", body)
}
