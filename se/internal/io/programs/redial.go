package programs

import (
	"net"
	neturl "net/url"
	"time"

	"github.com/nats-io/nats.go"
)

// Redial gives the dialer of a hub client that follows a restarted hub (HUB1.7 C9): each dial goes to the address
// of the URL that url gives then, whatever address the client asks for. The hub is se itself; its dial moved here
// from the hub, which is no door (DEC-U63).
func Redial(url func() (string, error)) nats.CustomDialer { return redialer{url} }

type redialer struct{ url func() (string, error) }

func (r redialer) Dial(network, _ string) (net.Conn, error) {
	s, err := r.url()
	if err != nil {
		return nil, err
	}
	u, err := neturl.Parse(s)
	if err != nil {
		return nil, err
	}
	return net.DialTimeout(network, u.Host, time.Second)
}
