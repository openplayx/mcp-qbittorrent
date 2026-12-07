package files

import (
	"syscall"
	"testing"
)

func TestBlockSizeUsesFragmentSize(t *testing.T) {
	if n := blockSize(&syscall.Statfs_t{Bsize: 1 << 20, Frsize: 4096}); n != 4096 {
		t.Fatal(n)
	}
	if n := blockSize(&syscall.Statfs_t{Bsize: 4096}); n != 4096 {
		t.Fatal(n)
	}
}
