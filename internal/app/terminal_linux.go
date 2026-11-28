//go:build linux

package app

import "syscall"

const (
	terminalGetAttrs = syscall.TCGETS
	terminalSetAttrs = syscall.TCSETS
)

func inputReady(fd uintptr, timeoutMillis int) bool {
	var set syscall.FdSet
	set.Bits[fd/64] |= 1 << (fd % 64)
	timeout := syscall.Timeval{Usec: int64(timeoutMillis * 1000)}
	n, err := syscall.Select(int(fd)+1, &set, nil, nil, &timeout)
	return err == nil && n > 0
}
