package hub

import (
	"errors"

	sio "se/internal/io/port"
	"se/internal/module"
	"se/internal/msg"
)

// Forwarded gives the hub of the workspace at top as a part in the module host sees it (MOD1.9.2): each operation
// goes through the subjects of the module host, on the hub of m, to the workspace's hub h. The module host runs modules.
// A test runs a part both ways with it. stop ends the forwarding.
func (m *Local) Forwarded(top string, h sio.Hub, modules ...string) (hb sio.Hub, stop func(), err error) {
	return m.forwarded(top, h, func(c Conn) Conn { return c }, modules)
}

// forwarded is Forwarded with each of the two connections as through gives it.
func (m *Local) forwarded(top string, h sio.Hub, through func(Conn) Conn, modules []string) (hb sio.Hub, stop func(), err error) {
	if h, _ := m.running(); h == nil {
		if err := m.Spawn(); err != nil {
			return nil, nil, err
		}
	}
	var ends [2]Conn // of the hub and of the module host
	for i := range ends {
		c, err := m.into(ModuleAccount(module.HostName, hostVersion))
		if err != nil {
			return nil, nil, err
		}
		ends[i] = through(c)
	}
	f, err := newForward(ends[0], Host{Workspace: func(t string) (sio.Hub, bool) { return h, t == top },
		Touch: func() {}, Finding: func(msg.Finding) {}, Clear: func(string) {}, Session: func(string, bool) {},
		Each: func(func(string, sio.Hub) func()) {}}, modules)
	if err != nil {
		return nil, nil, err
	}
	end := f.starter(top, h)
	stop = func() { f.close(); end(); ends[0].Close(); ends[1].Close() }
	hb, ok := module.Remote(ends[1], nil).Workspace(top)
	if !ok {
		stop()
		return nil, nil, errors.New("the forwarded workspace does not open")
	}
	return hb, stop, nil
}
