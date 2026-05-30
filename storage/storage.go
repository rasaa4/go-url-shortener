package storage

import "sync"

var (
	Memory = map[string]string{}
	Mu     sync.RWMutex
)
