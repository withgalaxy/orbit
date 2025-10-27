package hmr

import (
	"sync"
)

type ChangeDetector interface {
	DetectChange(filePath string) (ChangeType, error)
	Clear()
}

type ChangeType int

const (
	ChangeNone ChangeType = iota
	ChangeTemplate
	ChangeStyle
	ChangeScript
	ChangeFull
)

type FileTracker struct {
	cache map[string]string
	mu    sync.RWMutex
}

func NewFileTracker() *FileTracker {
	return &FileTracker{
		cache: make(map[string]string),
	}
}

func (t *FileTracker) TrackContent(filePath, content string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()

	hash := HashContent(content)
	oldHash, exists := t.cache[filePath]
	t.cache[filePath] = hash

	return !exists || oldHash != hash
}

func (t *FileTracker) GetHash(filePath string) string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.cache[filePath]
}

func (t *FileTracker) Clear() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cache = make(map[string]string)
}
