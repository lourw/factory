package tui

import (
	"fmt"
	"io"
	"strings"
	"sync"
)

// Live keeps a redrawable block of lines below streamed log output.
type Live struct {
	mu      sync.Mutex
	w       io.Writer
	cols    int
	block   []string
	drawn   int
	stopped bool
}

// NewLive returns a Live writing to w, clipping block lines to cols-1
// visible columns when cols > 1.
func NewLive(w io.Writer, cols int) *Live {
	return &Live{w: w, cols: cols}
}

// Log writes line above the block, redrawing the block below it.
func (l *Live) Log(line string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	var b strings.Builder
	if !l.stopped {
		l.erase(&b)
	}
	b.WriteString(line + "\n")
	if !l.stopped {
		l.draw(&b)
	}
	_, _ = io.WriteString(l.w, b.String())
}

// Set replaces the block and redraws it. It is a no-op after Stop.
func (l *Live) Set(block []string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.stopped {
		return
	}
	l.block = append([]string(nil), block...)
	var b strings.Builder
	l.erase(&b)
	l.draw(&b)
	_, _ = io.WriteString(l.w, b.String())
}

// Stop erases the block; later Log calls write plain lines.
func (l *Live) Stop() {
	l.mu.Lock()
	defer l.mu.Unlock()
	var b strings.Builder
	l.erase(&b)
	if b.Len() > 0 {
		_, _ = io.WriteString(l.w, b.String())
	}
	l.stopped = true
	l.block = nil
}

func (l *Live) erase(b *strings.Builder) {
	if l.drawn > 0 {
		fmt.Fprintf(b, "\x1b[%dA\r\x1b[J", l.drawn)
	}
	l.drawn = 0
}

func (l *Live) draw(b *strings.Builder) {
	for _, line := range l.block {
		if l.cols > 1 {
			line = Truncate(line, l.cols-1)
		}
		b.WriteString(line + "\n")
	}
	l.drawn = len(l.block)
}
