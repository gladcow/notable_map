package notable_map

import (
	"runtime"
	"strconv"
	"strings"
	"sync"
)

// There is no canonical way to detect goroutine ID,  so it is \some hack
// that can be stop working some day
func goroutineID() uint64 {
	b := make([]byte, 64)
	b = b[:runtime.Stack(b, false)]
	s := string(b)
	const prefix = "goroutine "
	if !strings.HasPrefix(s, prefix) {
		return 0
	}
	s = s[len(prefix):]
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == 0 {
		return 0
	}
	id, _ := strconv.ParseUint(s[:i], 10, 64)
	return id
}

type reentrantMutex struct {
	realMu    sync.Mutex // actual exclusion; held by the current logical owner
	stateMu   sync.Mutex // protects holderID and holdCount
	holdCount int
	holderID  uint64
}

func (r *reentrantMutex) Lock() {
	gid := goroutineID()
	r.stateMu.Lock()
	if r.holderID == gid {
		r.holdCount++
		r.stateMu.Unlock()
		return
	}
	r.stateMu.Unlock()

	// wait for exclusive access; we hold it until Unlock() when holdCount
	// reaches 0
	r.realMu.Lock()

	r.stateMu.Lock()
	r.holderID = gid
	r.holdCount = 1
	r.stateMu.Unlock()
}

func (r *reentrantMutex) Unlock() {
	// Any goroutine can unlock as with sync.Mutex
	r.stateMu.Lock()
	r.holdCount--
	if r.holdCount == 0 {
		r.holderID = 0
		r.stateMu.Unlock()
		r.realMu.Unlock()
		return
	}
	r.stateMu.Unlock()
}
