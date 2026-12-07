package files

import "syscall"

// blockSize is the unit of the block counts in st. That is Frsize; Bsize is
// only the preferred I/O size and can be larger: virtiofs reports 1 MiB
// against 4 KiB fragments.
func blockSize(st *syscall.Statfs_t) int64 {
	if st.Frsize > 0 {
		return int64(st.Frsize)
	}
	return int64(st.Bsize)
}
