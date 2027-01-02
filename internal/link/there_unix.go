//go:build !windows

package link

import (
	"net"

	"golang.org/x/sys/unix"
)

// Works is where somebody has tried this, or where it's nearly the same.
const Works = true

// There looks at the connection without reading from it. Nothing to read means
// that it's open. The end of it means that the other side has hung up.
func there(conn net.Conn) (open bool) {
	raw, err := conn.(*net.UnixConn).SyscallConn()
	if err != nil {
		return false
	}
	_ = raw.Control(func(fd uintptr) {
		n, _, err := unix.Recvfrom(int(fd), make([]byte, 1), unix.MSG_PEEK|unix.MSG_DONTWAIT)
		open = n > 0 || err == unix.EAGAIN || err == unix.EINTR
	})
	return open
}
