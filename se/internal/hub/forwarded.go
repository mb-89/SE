package hub

import (
	"errors"

	sio "se/internal/io"
	"se/internal/module"
	"se/internal/msg"
)

// Forwarded gives the hub of the workspace at top as a part in the module host sees it (MOD1.9.2): each operation
// goes through the subjects of the module host, in memory, to the workspace's hub h. A test runs a part both ways
// with it. stop ends the forwarding.
func Forwarded(top string, h sio.Hub) (hb sio.Hub, stop func(), err error) {
	fh := &fakeHub{alive: true, subs: map[string][]*fakeSub{}, grants: map[string]string{}, claims: newTally()}
	account := ModuleAccount(module.HostName, hostVersion)
	fh.mu.Lock()
	hc, mc := fh.conn(account), fh.conn(account)
	fh.mu.Unlock()
	f, err := newForward(hc, Host{Workspace: func(t string) (sio.Hub, bool) { return h, t == top },
		Touch: func() {}, Finding: func(msg.Finding) {}, Clear: func(string) {}, Session: func(string, bool) {},
		Each: func(func(string, sio.Hub) func()) {}})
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
