package railway

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Railway has issued tokens as UUIDs and, more recently, as prefixed strings (rlwy_acct_…,
// rlwy_wksp_…); each must reach the API exactly as given.
var tokenCases = []struct {
	name           string
	token          Token
	isProjectToken bool
	want           string
}{
	{"legacy uuid token", "0b3f6a52-7c1e-4d7a-9a51-2f4c8e9d1a6b", false, "Bearer 0b3f6a52-7c1e-4d7a-9a51-2f4c8e9d1a6b"},
	{"account token", "rlwy_acct_3kQ9xV7mN2pL8rT4wY6zB1cD5fG0hJ", false, "Bearer rlwy_acct_3kQ9xV7mN2pL8rT4wY6zB1cD5fG0hJ"},
	{"workspace token", "rlwy_wksp_8nR2tY5uI9oP3aS7dF1gH4jK6lZ0xC", false, "Bearer rlwy_wksp_8nR2tY5uI9oP3aS7dF1gH4jK6lZ0xC"},
	{"project token", "5e8d2c10-3f6b-4a9d-8c27-7b1e0f4a6d93", true, "5e8d2c10-3f6b-4a9d-8c27-7b1e0f4a6d93"},
}

// captureHeaders starts a server that records the headers of the first request and
// answers with the given status.
func captureHeaders(t *testing.T, status int) (*httptest.Server, <-chan http.Header) {
	t.Helper()

	got := make(chan http.Header, 1)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case got <- r.Header.Clone():
		default:
		}

		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"data":{}}`))
	}))
	t.Cleanup(srv.Close)

	return srv, got
}

// checkToken expects the token in the header for its kind, and nothing in the other one.
func checkToken(t *testing.T, got <-chan http.Header, isProjectToken bool, want string) {
	t.Helper()

	used, unused := "Authorization", "Project-Access-Token"
	if isProjectToken {
		used, unused = unused, used
	}

	select {
	case header := <-got:
		if header.Get(used) != want || header.Get(unused) != "" {
			t.Errorf("%s = %q, want %q; %s = %q, want none", used, header.Get(used), want, unused, header.Get(unused))
		}
	case <-time.After(5 * time.Second):
		t.Fatal("no request reached the server")
	}
}

func TestHTTPRequestsAuthenticateWithTheTokenAsIssued(t *testing.T) {
	for _, tc := range tokenCases {
		t.Run(tc.name, func(t *testing.T) {
			srv, got := captureHeaders(t, http.StatusOK)

			client, err := NewClient(AuthToken(tc.token), IsProjectToken(tc.isProjectToken), BaseURL(srv.URL), BaseSubscriptionURL(""))
			if err != nil {
				t.Fatalf("NewClient returned error: %v", err)
			}

			var res struct{}
			_ = client.Client.Exec(context.Background(), "query { __typename }", &res, nil)

			checkToken(t, got, tc.isProjectToken, tc.want)
		})
	}
}

func TestWebSocketHandshakeAuthenticatesWithTheTokenAsIssued(t *testing.T) {
	for _, tc := range tokenCases {
		t.Run(tc.name, func(t *testing.T) {
			srv, got := captureHeaders(t, http.StatusUnauthorized)

			client, err := NewClient(
				AuthToken(tc.token),
				IsProjectToken(tc.isProjectToken),
				BaseURL(""),
				BaseSubscriptionURL("ws"+strings.TrimPrefix(srv.URL, "http")),
			)
			if err != nil {
				t.Fatalf("NewClient returned error: %v", err)
			}

			if _, err := client.CreateWebSocketSubscription(context.Background(), struct{}{}); err == nil {
				t.Fatal("expected the rejected handshake to return an error")
			}

			checkToken(t, got, tc.isProjectToken, tc.want)
		})
	}
}

func TestNewClientRejectsAnEmptyToken(t *testing.T) {
	_, err := NewClient(AuthToken(""), IsProjectToken(false), BaseURL("http://localhost"), BaseSubscriptionURL(""))
	if err == nil || err.Error() != "auth token must not be empty" {
		t.Errorf("NewClient(AuthToken(\"\")) error = %v, want \"auth token must not be empty\"", err)
	}
}
