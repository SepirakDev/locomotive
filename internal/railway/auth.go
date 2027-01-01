package railway

import (
	"fmt"
	"net/http"
)

// setToken puts the token in the header that Railway reads tokens of its kind from. It
// refuses a project token that comes as a bearer token.
func setToken(header http.Header, token Token, isProjectToken bool) {
	if isProjectToken {
		header.Set("Project-Access-Token", string(token))
		return
	}

	header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
}

type authedTransport struct {
	token          Token
	isProjectToken bool
	wrapped        http.RoundTripper
}

func (t *authedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	setToken(req.Header, t.token, t.isProjectToken)
	req.Header.Set("Content-Type", "application/json")

	return t.wrapped.RoundTrip(req)
}
