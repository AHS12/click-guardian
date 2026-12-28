package hooks

import (
	"unsafe"

	"golang.org/x/sys/unix"
)

// ioctl makes a request that reads or fills a buffer.
func ioctl(fd int, request uint, buf []byte) error {
	if _, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), uintptr(request), uintptr(unsafe.Pointer(&buf[0]))); errno != 0 {
		return errno
	}
	return nil
}
