package watcher

import (
	"bufio"
	"log"
	"os"
	"strings"
	"sync"

	"github.com/fsnotify/fsnotify"
)

// FileWatcher watches a single file and notifies subscribers of changes.
type FileWatcher struct {
	filePath    string
	fsWatcher   *fsnotify.Watcher
	subscribers map[chan FileEvent]struct{}
	mu          sync.RWMutex
	done        chan struct{}
}

type FileEvent struct {
	Type string // "update", "error"
	Err  error
}

// New creates a new FileWatcher for the given file path.
func New(filePath string) (*FileWatcher, error) {
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	if err := fsw.Add(filePath); err != nil {
		fsw.Close()
		return nil, err
	}

	fw := &FileWatcher{
		filePath:    filePath,
		fsWatcher:   fsw,
		subscribers: make(map[chan FileEvent]struct{}),
		done:        make(chan struct{}),
	}

	go fw.loop()
	return fw, nil
}

func (fw *FileWatcher) loop() {
	defer close(fw.done)
	for {
		select {
		case event, ok := <-fw.fsWatcher.Events:
			if !ok {
				fw.broadcast(FileEvent{Type: "error", Err: nil})
				return
			}
			if event.Has(fsnotify.Write) {
				fw.broadcast(FileEvent{Type: "update"})
			}
			if event.Has(fsnotify.Remove) || event.Has(fsnotify.Rename) {
				fw.broadcast(FileEvent{Type: "error", Err: os.ErrNotExist})
				return
			}
		case err, ok := <-fw.fsWatcher.Errors:
			if !ok {
				return
			}
			log.Printf("watcher error for %s: %v", fw.filePath, err)
			fw.broadcast(FileEvent{Type: "error", Err: err})
		}
	}
}

func (fw *FileWatcher) broadcast(evt FileEvent) {
	fw.mu.RLock()
	defer fw.mu.RUnlock()
	for ch := range fw.subscribers {
		select {
		case ch <- evt:
		default:
			// drop if subscriber is slow
		}
	}
}

// Subscribe returns a channel that receives file events.
func (fw *FileWatcher) Subscribe() chan FileEvent {
	ch := make(chan FileEvent, 8)
	fw.mu.Lock()
	fw.subscribers[ch] = struct{}{}
	fw.mu.Unlock()
	return ch
}

// Unsubscribe removes a subscriber channel.
func (fw *FileWatcher) Unsubscribe(ch chan FileEvent) {
	fw.mu.Lock()
	delete(fw.subscribers, ch)
	fw.mu.Unlock()
}

// Close stops the watcher.
func (fw *FileWatcher) Close() error {
	return fw.fsWatcher.Close()
}

// CountLines counts non-empty lines in a file.
func CountLines(filePath string) (int, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	count := 0
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 10*1024*1024)
	for scanner.Scan() {
		if strings.TrimSpace(scanner.Text()) != "" {
			count++
		}
	}
	return count, scanner.Err()
}

// WatcherHub manages watchers for multiple files, sharing watchers across subscribers.
type WatcherHub struct {
	watchers map[string]*managedWatcher
	mu       sync.Mutex
}

type managedWatcher struct {
	fw       *FileWatcher
	refCount int
}

func NewHub() *WatcherHub {
	return &WatcherHub{
		watchers: make(map[string]*managedWatcher),
	}
}

// Get returns a FileWatcher for the given path, creating one if needed.
func (h *WatcherHub) Get(filePath string) (*FileWatcher, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if mw, ok := h.watchers[filePath]; ok {
		mw.refCount++
		return mw.fw, nil
	}

	fw, err := New(filePath)
	if err != nil {
		return nil, err
	}

	h.watchers[filePath] = &managedWatcher{fw: fw, refCount: 1}
	return fw, nil
}

// Release decrements the ref count and closes the watcher if no more subscribers.
func (h *WatcherHub) Release(filePath string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	mw, ok := h.watchers[filePath]
	if !ok {
		return
	}

	mw.refCount--
	if mw.refCount <= 0 {
		mw.fw.Close()
		delete(h.watchers, filePath)
	}
}
