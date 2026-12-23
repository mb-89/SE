package hub

import (
	"errors"

	sio "se/internal/io"
	"se/internal/module"
	"se/internal/msg"
)

// Forwarded gives the hub of the workspace at top as a part in the module host sees it (MOD1.9.2): each operation
// goes through the subjects of the module host, in memory, to the workspace's hub h. The module host runs modules. A
// test runs a part both ways with it. stop ends the forwarding.
func Forwarded(top string, h sio.Hub, modules ...string) (hb sio.Hub, stop func(), err error) {
	return forwarded(top, h, func(c Conn) Conn { return c }, modules)
}

// forwarded is Forwarded with each of the two connections as through gives it.
func forwarded(top string, h sio.Hub, through func(Conn) Conn, modules []string) (hb sio.Hub, stop func(), err error) {
	fh := newFakeHub()
	account := ModuleAccount(module.HostName, hostVersion)
	fh.router.mu.Lock()
	hc, mc := through(fh.conn(account)), through(fh.conn(account))
	fh.router.mu.Unlock()
	f, err := newForward(hc, Host{Workspace: func(t string) (sio.Hub, bool) { return h, t == top },
		Touch: func() {}, Finding: func(msg.Finding) {}, Clear: func(string) {}, Session: func(string, bool) {},
		Each: func(func(string, sio.Hub) func()) {}}, modules)
	if err != nil {
		return nil, nil, err
	}
	end := f.starter(top, h)
	stop = func() { f.close(); end(); fh.end() }
	hb, ok := module.Remote(mc, nil).Workspace(top)
	if !ok {
		stop()
		return nil, nil, errors.New("the forwarded workspace does not open")
	}
	return hb, stop, nil
}
