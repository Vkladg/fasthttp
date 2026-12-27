package fasthttp

import (
	"net"
	"syscall"
	"testing"
	"time"
)

// TestTCPDialerUnresponsiveAddress checks that an address that doesn't answer
// leaves time to dial the next one.
func TestTCPDialerUnresponsiveAddress(t *testing.T) {
	t.Parallel()

	good, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer good.Close()
	_, port, _ := net.SplitHostPort(good.Addr().String())
	dead, err := net.Listen("tcp4", "127.0.0.2:"+port)
	if err != nil {
		t.Fatal(err)
	}
	defer dead.Close()

	// Linux drops new connections once the accept queue is full. Shrink it to
	// one connection, and fill it.
	rc, err := dead.(*net.TCPListener).SyscallConn() //nolint:forcetypeassert
	if err != nil {
		t.Fatal(err)
	}
	var listenErr error
	if err = rc.Control(func(fd uintptr) { listenErr = syscall.Listen(int(fd), 0) }); err != nil || listenErr != nil {
		t.Fatal(err, listenErr)
	}
	queued, err := net.Dial("tcp4", dead.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer queued.Close()

	// The first dial starts with the second address.
	dialer := &TCPDialer{Resolver: &staticResolver{
		addrs: []net.IPAddr{{IP: net.IPv4(127, 0, 0, 1)}, {IP: net.IPv4(127, 0, 0, 2)}},
	}}
	conn, err := dialer.DialTimeout("example.com:"+port, 4*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
}
