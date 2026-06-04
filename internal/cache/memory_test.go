package cache

import (
	"bytes"
	"testing"
)

func TestMemoryGet(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(*Memory)
		key       string
		want      []byte
		wantFound bool
	}{
		{
			name: "returns cached value when key exists",
			setup: func(c *Memory) {
				c.Set("/posts/1", []byte("cached response"))
			},
			key:       "/posts/1",
			want:      []byte("cached response"),
			wantFound: true,
		},
		{
			name:      "returns false when key does not exist",
			setup:     func(c *Memory) {},
			key:       "/missing",
			want:      nil,
			wantFound: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cache := NewMemory()
			tt.setup(cache)

			got, found := cache.Get(tt.key)

			if found != tt.wantFound {
				fatal(t, found, tt.wantFound)
			}

			if !bytes.Equal(got, tt.want) {
				fatal(t, string(got), string(tt.want))
			}
		})
	}
}
func TestMemoryConcurrentAccess(t *testing.T) {
	cache := NewMemory()

	done := make(chan struct{})

	for range 100 {
		go func() {
			cache.Set("key", []byte("value"))
			cache.Get("key")
			done <- struct{}{}
		}()
	}

	for range 100 {
		<-done
	}
}
func TestMemoryOverwriteValue(t *testing.T) {
	cache := NewMemory()

	cache.Set("key", []byte("first"))
	cache.Set("key", []byte("second"))

	got, found := cache.Get("key")

	if !found {
		fatal(t, found, true)
	}

	if string(got) != "second" {
		fatal(t, string(got), "second")
	}
}
func fatal(t *testing.T, got, want any) {
	t.Helper()
	t.Fatalf("got %v, want %v", got, want)
}
