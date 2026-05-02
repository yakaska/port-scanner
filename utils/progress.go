package utils

import (
	"fmt"
	"strings"
	"sync/atomic"
	"time"
)

func ProgressBar(processed *atomic.Int64, total int64, done <-chan struct{}) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			printProgress(processed.Load(), total)
		case <-done:
			printProgress(total, total)
			fmt.Println()
			return
		}
	}
}

func printProgress(done, total int64) {
	const width = 40
	pct := float64(done) / float64(total)
	filled := int(pct * float64(width))

	bar := strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
	fmt.Printf("\r[%s] %d/%d (%.1f%%)", bar, done, total, pct*100)
}
