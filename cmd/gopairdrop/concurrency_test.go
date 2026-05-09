package main

import (
	"fmt"
	"sync"
	"testing"

	"github.com/gopairdrop/gopairdrop/internal/pairdrop"
	"github.com/gopairdrop/gopairdrop/internal/tui"
)

func TestTransferState_ConcurrentAccess(t *testing.T) {
	ts := &transferState{}

	const goroutines = 50
	var wg sync.WaitGroup
	wg.Add(goroutines * 3)

	// Concurrent setters.
	for i := range goroutines {
		go func(i int) {
			defer wg.Done()
			ts.set(
				fmt.Sprintf("peer-%d", i),
				fmt.Sprintf("name-%d", i),
				[]tui.FileInfo{{Name: fmt.Sprintf("file-%d.txt", i), Size: int64(i)}},
				tui.DirSend,
			)
		}(i)
	}

	// Concurrent getters.
	for range goroutines {
		go func() {
			defer wg.Done()
			peerID, peerName, files, dir := ts.get()
			// Use the values to prevent the compiler from optimizing away the read.
			_ = peerID
			_ = peerName
			_ = files
			_ = dir
		}()
	}

	// Concurrent clearers.
	for range goroutines {
		go func() {
			defer wg.Done()
			ts.clear()
		}()
	}

	wg.Wait()
}

func TestPeerNames_ConcurrentAccess(t *testing.T) {
	// Replicate the sync.RWMutex + map + resolveName closure pattern from
	// bridgeEvents in main.go to verify it is race-free under -race.
	var mu sync.RWMutex
	names := make(map[string]pairdrop.PeerName)
	resolveName := func(peerID string) string {
		mu.RLock()
		defer mu.RUnlock()
		if n, ok := names[peerID]; ok {
			return n.DisplayName
		}
		return "A peer"
	}

	const goroutines = 50
	var wg sync.WaitGroup
	wg.Add(goroutines * 3)

	// Writers: add peers.
	for i := range goroutines {
		go func(i int) {
			defer wg.Done()
			id := fmt.Sprintf("peer-%d", i)
			mu.Lock()
			names[id] = pairdrop.PeerName{
				DisplayName: fmt.Sprintf("User %d", i),
				DeviceName:  fmt.Sprintf("Device %d", i),
			}
			mu.Unlock()
		}(i)
	}

	// Readers: resolve names concurrently with writes.
	for i := range goroutines {
		go func(i int) {
			defer wg.Done()
			_ = resolveName(fmt.Sprintf("peer-%d", i))
		}(i)
	}

	// Deleters: remove peers concurrently.
	for i := range goroutines {
		go func(i int) {
			defer wg.Done()
			id := fmt.Sprintf("peer-%d", i)
			mu.Lock()
			delete(names, id)
			mu.Unlock()
		}(i)
	}

	wg.Wait()
}
