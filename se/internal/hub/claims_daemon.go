package hub

// The daemon's side of the claims (HUB1.7): the admin account answers hub.claim, hub.release and hub.count and
// exports them; each workspace account imports them with the server's request info shared, so the daemon learns
// the account and the client id of the asker from the server, not from the ask (C2). A connection to the system
// account hears each disconnect and drops that client's claims (C4).

import (
	"encoding/json"
	"fmt"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
)

// disconnects is the subject of the server's disconnect events, for every account.
const disconnects = "$SYS.ACCOUNT.*.DISCONNECT"

// holderOf names a client as a holder of claims: its account and its client id on this server.
func holderOf(c *server.ClientInfo) string {
	if c == nil || c.Account == "" {
		return ""
	}
	return fmt.Sprintf("%s.%d", c.Account, c.ID)
}

// exportClaims makes the admin account export the claim requests and the count stream.
func exportClaims(s *server.Server) (*server.Account, error) {
	admin, _ := s.LookupOrRegisterAccount(adminAccount)
	for _, subj := range claimSubjects() {
		if err := admin.AddServiceExport(subj, nil); err != nil {
			return nil, err
		}
	}
	return admin, admin.AddStreamExport(countPrefix+">", nil)
}

// importClaims makes the workspace account acc import the claims of the admin account, with the request info
// shared.
func importClaims(s *server.Server, acc *server.Account) error {
	admin, err := exportClaims(s)
	if err != nil {
		return err
	}
	for _, subj := range claimSubjects() {
		if err := acc.AddServiceImport(admin, subj, subj); err != nil {
			return err
		}
		if err := acc.SetServiceImportSharing(admin, subj, true); err != nil {
			return err
		}
	}
	return acc.AddStreamImport(admin, countPrefix+">", "")
}

// serveClaims answers the claims on the admin connection nc and drops the claims of each client that disconnects,
// heard on a connection to the system account with the token sys. It gives the stop function.
func serveClaims(s *server.Server, nc *nats.Conn, sys string) (func(), error) {
	if _, err := exportClaims(s); err != nil {
		return nil, err
	}
	t := newTally()
	publish := func(subject string, data []byte) { _ = nc.Publish(subject, data) }
	var subs []*nats.Subscription
	stop := func() {
		for _, x := range subs {
			_ = x.Unsubscribe()
		}
	}
	for _, subj := range claimSubjects() {
		x, err := nc.Subscribe(subj, func(m *nats.Msg) {
			var who server.ClientInfo
			holder := ""
			if m.Header != nil && json.Unmarshal([]byte(m.Header.Get(server.ClientInfoHdr)), &who) == nil {
				holder = holderOf(&who)
			}
			reply, changed := t.answer(m.Subject, m.Data, holder)
			_ = m.Respond(reply)
			if changed != nil {
				var a countAnswer
				_ = json.Unmarshal(changed, &a)
				publish(CountSubject(a.Resource), changed)
			}
		})
		if err != nil {
			stop()
			return nil, err
		}
		subs = append(subs, x)
	}
	sc, err := nats.Connect(s.ClientURL(), nats.Token(sys), nats.InProcessServer(s))
	if err != nil {
		stop()
		return nil, fmt.Errorf("the hub's connection to the system account: %w", err)
	}
	if _, err := sc.Subscribe(disconnects, func(m *nats.Msg) {
		var e server.DisconnectEventMsg
		if json.Unmarshal(m.Data, &e) != nil {
			return
		}
		for subject, data := range t.drop(holderOf(&e.Client)) {
			publish(subject, data)
		}
	}); err != nil {
		sc.Close()
		stop()
		return nil, err
	}
	if err := sc.Flush(); err != nil {
		sc.Close()
		stop()
		return nil, err
	}
	return func() { stop(); sc.Close() }, nil
}
