//go:build !linux

package files

import "syscall"

// blockSize is the unit of the block counts in st.
func blockSize(st *syscall.Statfs_t) int64 { return int64(st.Bsize) }
