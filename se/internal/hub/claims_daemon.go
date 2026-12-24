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

// importClaims makes the workspace account acc import the claims of the admin account, with the request info
// shared.
func importClaims(s *server.Server, acc *server.Account) error {
	admin, _ := s.LookupOrRegisterAccount(adminAccount)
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

// serveClaims makes the admin account export the claim requests and the count stream, answers the claims on its
// connection nc, and drops the claims of each client that disconnects, heard on a connection to the system account with
// the token sys. It gives the stop function; nc ends its answers.
func serveClaims(s *server.Server, nc *nats.Conn, sys string) (stop func(), err error) {
	admin, _ := s.LookupOrRegisterAccount(adminAccount)
	if err := admin.AddStreamExport(countPrefix+">", nil); err != nil {
		return nil, err
	}
	t := newTally(func(subject string, data []byte) { _ = nc.Publish(subject, data) })
	for _, subj := range claimSubjects() {
		if err := admin.AddServiceExport(subj, nil); err != nil {
			return nil, err
		}
		if _, err := nc.Subscribe(subj, func(m *nats.Msg) {
			var who server.ClientInfo
			holder := ""
			if m.Header != nil && json.Unmarshal([]byte(m.Header.Get(server.ClientInfoHdr)), &who) == nil {
				holder = holderOf(&who)
			}
			_ = m.Respond(t.answer(m.Subject, m.Data, holder))
		}); err != nil {
			return nil, err
		}
	}
	sc, err := nats.Connect(s.ClientURL(), nats.Token(sys), nats.InProcessServer(s))
	if err != nil {
		return nil, fmt.Errorf("the hub's connection to the system account: %w", err)
	}
	if _, err = sc.Subscribe(disconnects, func(m *nats.Msg) {
		var e server.DisconnectEventMsg
		if json.Unmarshal(m.Data, &e) == nil {
			t.drop(holderOf(&e.Client))
		}
	}); err == nil {
		err = sc.Flush()
	}
	if err != nil {
		sc.Close()
		return nil, err
	}
	return sc.Close, nil
}
