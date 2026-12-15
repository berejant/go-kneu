package kneu

import (
	"github.com/stretchr/testify/assert"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDefaultHttpClient(t *testing.T) {
	assert.Equal(t, DefaultTimeout, DefaultHttpClient.Timeout)
	assert.Equal(t, 10*time.Second, DefaultTimeout)
	assert.Nil(t, DefaultHttpClient.Transport)
}

// stubTransport answers every request with statusCode and body and keeps the
// last request and the body of its response.
type stubTransport struct {
	statusCode int
	body       string

	request      *http.Request
	responseBody *stubBody
}

func (transport *stubTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	transport.request = request
	transport.responseBody = &stubBody{Reader: strings.NewReader(transport.body)}

	return &http.Response{
		StatusCode: transport.statusCode,
		Header:     http.Header{},
		Body:       transport.responseBody,
		Request:    request,
	}, nil
}

type stubBody struct {
	io.Reader
	closed bool
}

func (body *stubBody) Close() error {
	body.closed = true
	return nil
}

// setDefaultHttpClient replaces DefaultHttpClient until the end of the test.
func setDefaultHttpClient(t *testing.T, httpClient *http.Client) {
	originalHttpClient := DefaultHttpClient
	DefaultHttpClient = httpClient
	t.Cleanup(func() {
		DefaultHttpClient = originalHttpClient
	})
}

// newSlowServer starts a server that answers in a second, or once the client
// gives up, and returns it with a client that gives up after 50 milliseconds.
func newSlowServer(t *testing.T) (*httptest.Server, *http.Client) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The server cancels r.Context() on disconnect only once the body is read.
		_, _ = io.Copy(io.Discard, r.Body)
		select {
		case <-r.Context().Done():
		case <-time.After(time.Second):
		}
	}))
	t.Cleanup(server.Close)

	httpClient := server.Client()
	httpClient.Timeout = 50 * time.Millisecond

	return server, httpClient
}

func assertTimeoutError(t *testing.T, err error) {
	var netErr net.Error
	if assert.ErrorAs(t, err, &netErr) {
		assert.True(t, netErr.Timeout(), err.Error())
	}
}
