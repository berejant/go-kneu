package kneu

import (
	"context"
	"github.com/h2non/gock"
	"github.com/stretchr/testify/assert"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestOauthClient_GetOauthUrl(t *testing.T) {
	client := OauthClient{
		ClientId: 100,
	}

	expectedUrl := AuthBaseUri + "/oauth?response_type=code&client_id=100&redirect_uri=http%3A%2F%2Fself%2Fredirect.html&state=state88"
	redirectUrl := client.GetOauthUrl("http://self/redirect.html", "state88")

	assert.Equal(t, expectedUrl, redirectUrl)
}

func TestOauthClient_GetOauthToken(t *testing.T) {
	clientId := uint(100)
	clientSecret := "test_secret"
	redirectUri := "http://localhost/redirect_uri"

	expectedPost := "client_id=100&client_secret=test_secret&code=test_code&redirect_uri=http%3A%2F%2Flocalhost%2Fredirect_uri&grant_type=authorization_code"

	defer gock.Off()

	t.Run("success", func(t *testing.T) {
		gock.New(AuthBaseUri).
			Post("/oauth/token").
			MatchType("url").
			BodyString(expectedPost).
			Reply(200).
			JSON(`{
				"access_token": "00000eb1ed29a47b4c38f9700d49AA00",
				"token_type":   "Bearer",
				"expires_in":   7200,
				"user_id":      999
			}`)

		client := OauthClient{
			ClientId:     clientId,
			ClientSecret: clientSecret,
		}

		tokenResponse, err := client.GetOauthToken(t.Context(), redirectUri, "test_code")

		assert.NoError(t, err)
		assert.Equal(t, "00000eb1ed29a47b4c38f9700d49AA00", tokenResponse.AccessToken)
		assert.Equal(t, "Bearer", tokenResponse.TokenType)
		assert.Equal(t, 7200, tokenResponse.ExpiresIn)
		assert.Equal(t, uint(999), tokenResponse.UserId)
	})

	t.Run("http_error", func(t *testing.T) {
		gock.New(AuthBaseUri).
			Post("/oauth/token").
			MatchType("url").
			BodyString(expectedPost).
			Reply(500)

		client := OauthClient{
			ClientId:     clientId,
			ClientSecret: clientSecret,
		}

		_, err := client.GetOauthToken(t.Context(), redirectUri, "test_code")

		assert.Error(t, err)
		assert.Equal(t, "Receive http code: 500", err.Error())
	})

	t.Run("api_error", func(t *testing.T) {
		gock.New(AuthBaseUri).
			Post("/oauth/token").
			MatchType("url").
			BodyString(expectedPost).
			Reply(404).
			JSON(`{
				"error": "Fake",
				"error_description": "Test error description"
			}`)

		client := OauthClient{
			ClientId:     clientId,
			ClientSecret: clientSecret,
		}

		_, err := client.GetOauthToken(t.Context(), redirectUri, "test_code")

		assert.Error(t, err)
		assert.Equal(t, "Fake: Test error description", err.Error())
	})

	t.Run("invalid_base_uri", func(t *testing.T) {
		client := OauthClient{
			ClientId:     clientId,
			ClientSecret: clientSecret,
			BaseUri:      "://auth.kneu.edu.ua",
		}

		var tokenResponse OauthTokenResponse
		var err error
		assert.NotPanics(t, func() {
			tokenResponse, err = client.GetOauthToken(t.Context(), redirectUri, "test_code")
		})
		assert.ErrorContains(t, err, "missing protocol scheme")
		assert.Empty(t, tokenResponse)
	})

	t.Run("timeout", func(t *testing.T) {
		server, httpClient := newSlowServer(t, nil)

		client := OauthClient{
			ClientId:     clientId,
			ClientSecret: clientSecret,
			BaseUri:      server.URL,
			HttpClient:   httpClient,
		}

		// The Timeout of HttpClient applies within a longer deadline of ctx.
		ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
		defer cancel()

		tokenResponse, err := client.GetOauthToken(ctx, redirectUri, "test_code")

		assertTimeoutError(t, err)
		assert.Empty(t, tokenResponse)
	})

	t.Run("context_canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		// The caller goes away while KNEU prepares the answer.
		server, httpClient := newSlowServer(t, cancel)
		httpClient.Timeout = DefaultTimeout

		client := OauthClient{
			ClientId:     clientId,
			ClientSecret: clientSecret,
			BaseUri:      server.URL,
			HttpClient:   httpClient,
		}

		tokenResponse, err := client.GetOauthToken(ctx, redirectUri, "test_code")

		assert.ErrorIs(t, err, context.Canceled)
		assert.Empty(t, tokenResponse)
	})

	t.Run("context_canceled_before_request", func(t *testing.T) {
		var requested atomic.Bool
		server, httpClient := newSlowServer(t, func() { requested.Store(true) })

		client := OauthClient{
			ClientId:     clientId,
			ClientSecret: clientSecret,
			BaseUri:      server.URL,
			HttpClient:   httpClient,
		}

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		tokenResponse, err := client.GetOauthToken(ctx, redirectUri, "test_code")

		assert.ErrorIs(t, err, context.Canceled)
		assert.Empty(t, tokenResponse)
		assert.False(t, requested.Load())
	})

	t.Run("context_deadline_before_timeout", func(t *testing.T) {
		server, httpClient := newSlowServer(t, nil)
		httpClient.Timeout = DefaultTimeout

		client := OauthClient{
			ClientId:     clientId,
			ClientSecret: clientSecret,
			BaseUri:      server.URL,
			HttpClient:   httpClient,
		}

		ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
		defer cancel()

		start := time.Now()
		tokenResponse, err := client.GetOauthToken(ctx, redirectUri, "test_code")

		assert.ErrorIs(t, err, context.DeadlineExceeded)
		assertTimeoutError(t, err)
		// The server answers in a second and HttpClient gives up in 10.
		assert.Less(t, time.Since(start), time.Second)
		assert.Empty(t, tokenResponse)
	})

	t.Run("concurrent_requests_with_empty_base_uri", func(t *testing.T) {
		client := OauthClient{
			ClientId:     clientId,
			ClientSecret: clientSecret,
			HttpClient: &http.Client{
				Transport: answerOnly(AuthBaseUri+"/oauth/token", `{"access_token": "00000eb1ed29a47b4c38f9700d49AA00"}`),
			},
		}

		var waitGroup sync.WaitGroup
		for range 8 {
			waitGroup.Go(func() {
				oauthUrl := client.GetOauthUrl(redirectUri, "state88")
				tokenResponse, err := client.GetOauthToken(t.Context(), redirectUri, "test_code")

				assert.Contains(t, oauthUrl, AuthBaseUri+"/oauth?")
				assert.NoError(t, err)
				assert.Equal(t, "00000eb1ed29a47b4c38f9700d49AA00", tokenResponse.AccessToken)
			})
		}
		waitGroup.Wait()

		assert.Empty(t, client.BaseUri)
	})

	t.Run("nil_http_client_uses_default", func(t *testing.T) {
		transport := &stubTransport{statusCode: 200, body: `{"access_token": "00000eb1ed29a47b4c38f9700d49AA00"}`}
		setDefaultHttpClient(t, &http.Client{Transport: transport})

		client := OauthClient{
			ClientId:     clientId,
			ClientSecret: clientSecret,
		}

		tokenResponse, err := client.GetOauthToken(t.Context(), redirectUri, "test_code")

		assert.NoError(t, err)
		assert.Equal(t, "00000eb1ed29a47b4c38f9700d49AA00", tokenResponse.AccessToken)
		if assert.NotNil(t, transport.request) {
			assert.Equal(t, http.MethodPost, transport.request.Method)
			assert.Equal(t, AuthBaseUri+"/oauth/token", transport.request.URL.String())
			assert.Equal(t, "application/x-www-form-urlencoded", transport.request.Header.Get("Content-Type"))
		}
	})

	for _, testCase := range []struct {
		name       string
		statusCode int
		body       string
	}{
		{name: "success", statusCode: 200, body: `{"access_token": "00000eb1ed29a47b4c38f9700d49AA00"}`},
		{name: "http_error", statusCode: 500},
		{name: "api_error", statusCode: 404, body: `{"error": "Fake", "error_description": "Test error description"}`},
	} {
		t.Run("closes_body_on_"+testCase.name, func(t *testing.T) {
			transport := &stubTransport{statusCode: testCase.statusCode, body: testCase.body}

			client := OauthClient{
				ClientId:     clientId,
				ClientSecret: clientSecret,
				HttpClient:   &http.Client{Transport: transport},
			}

			_, _ = client.GetOauthToken(t.Context(), redirectUri, "test_code")

			if assert.NotNil(t, transport.responseBody) {
				assert.True(t, transport.responseBody.closed)
			}
		})
	}
}
