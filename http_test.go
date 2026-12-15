package kneu

import (
	"errors"
	"github.com/h2non/gock"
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

// mockKneu starts a gock mock of a request to AuthBaseUri. gock intercepts the requests of
// http.DefaultTransport, which DefaultHttpClient uses, until the end of the test, which checks
// that every request mocked was made.
func mockKneu(t *testing.T) *gock.Request {
	t.Helper()
	t.Cleanup(func() {
		assert.True(t, gock.IsDone(), "a mocked request was not made")
		gock.Off()
	})
	return gock.New(AuthBaseUri)
}

// setDefaultHttpClient replaces DefaultHttpClient until the end of the test.
func setDefaultHttpClient(t *testing.T, httpClient *http.Client) {
	originalHttpClient := DefaultHttpClient
	DefaultHttpClient = httpClient
	t.Cleanup(func() {
		DefaultHttpClient = originalHttpClient
	})
}

// roundTripFunc is an http.RoundTripper without state, so it serves
// concurrent requests.
type roundTripFunc func(request *http.Request) (*http.Response, error)

func (roundTrip roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return roundTrip(request)
}

// answerOnly returns a transport, safe for concurrent requests, that answers
// a request to url with 200 and body and fails a request to any other URL.
func answerOnly(url string, body string) http.RoundTripper {
	return roundTripFunc(func(request *http.Request) (*http.Response, error) {
		if request.URL.String() != url {
			return nil, errors.New("unexpected request to " + request.URL.String())
		}

		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{},
			Body:       io.NopCloser(strings.NewReader(body)),
			Request:    request,
		}, nil
	})
}

// newSlowServer starts a server that calls onRequest, unless it is nil, when
// a request arrives and answers in a second, or once the client gives up. It
// returns the server with a client that gives up after 50 milliseconds.
func newSlowServer(t *testing.T, onRequest func()) (*httptest.Server, *http.Client) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The server cancels r.Context() on disconnect only once the body is read.
		_, _ = io.Copy(io.Discard, r.Body)
		if onRequest != nil {
			onRequest()
		}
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
