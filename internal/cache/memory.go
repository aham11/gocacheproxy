package cache

import (
	"sync"
)

type Memory struct {
	mu    sync.RWMutex
	store map[string][]byte
}

func NewMempry() *Memory {
	return &Memory{
		store: make(map[string][]byte),
	}
}
