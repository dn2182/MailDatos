package smtpserver

import (
	"errors"

	"github.com/emersion/go-sasl"
)

// loginServer implements the obsolete-but-common SASL LOGIN mechanism on the
// server side (go-sasl ships only the client). It prompts for username then
// password, tolerating a username sent as the initial response.
type loginServer struct {
	authenticate func(username, password string) error
	username     string
	state        int
}

func newLoginServer(authenticate func(username, password string) error) sasl.Server {
	return &loginServer{authenticate: authenticate}
}

func (l *loginServer) Next(response []byte) (challenge []byte, done bool, err error) {
	switch l.state {
	case 0:
		// AUTH LOGIN with an initial response carries the username directly.
		if response != nil {
			l.username = string(response)
			l.state = 2
			return []byte("Password:"), false, nil
		}
		l.state = 1
		return []byte("Username:"), false, nil
	case 1:
		l.username = string(response)
		l.state = 2
		return []byte("Password:"), false, nil
	case 2:
		l.state = 3
		return nil, true, l.authenticate(l.username, string(response))
	default:
		return nil, false, errors.New("sasl login: unexpected state")
	}
}
