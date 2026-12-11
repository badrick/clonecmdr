package model

import (
	"net"
	"os"
)

// Instance is the running primary instance; it receives activation requests from later starts.
type Instance struct {
	ln net.Listener
}

// AcquireInstance returns (instance, true) for the primary instance and (nil, false) when another
// instance is running and has been asked to show itself.
func AcquireInstance(path string) (*Instance, bool, error) {
	if conn, err := net.Dial("unix", path); err == nil {
		allowForeground()
		_, err = conn.Write([]byte("show\n"))
		conn.Close()
		return nil, false, err
	}
	// a socket file left by a crashed instance would block Listen
	_ = os.Remove(path)
	ln, err := net.Listen("unix", path)
	if err != nil {
		return nil, false, err
	}
	return &Instance{ln: ln}, true, nil
}

// OnActivate calls f from a goroutine whenever another start asks this instance to show itself.
func (i *Instance) OnActivate(f func()) {
	go func() {
		for {
			conn, err := i.ln.Accept()
			if err != nil {
				return
			}
			conn.Close()
			f()
		}
	}()
}

func (i *Instance) Close() error {
	return i.ln.Close()
}
