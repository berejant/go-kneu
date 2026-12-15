package kneu

import (
	"context"
	"fmt"
	"github.com/h2non/gock"
	"github.com/stretchr/testify/assert"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestApiClient_GetUserMe(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		expectedUserMe := UserMeResponse{
			Id:           999,
			Email:        "test@example.com",
			Name:         "Петренко Петр Петрович",
			LastName:     "Петренко",
			FirstName:    "Петр",
			MiddleName:   "Петрович",
			Type:         "student",
			StudentId:    123,
			GroupId:      50,
			Gender:       "male",
			TeacherId:    0,
			DepartmentId: 0,
		}

		client := ApiClient{
			AccessToken: "test-access-token",
		}

		gock.New(AuthBaseUri).
			Get("/api/user/me").
			MatchHeader("Authorization", "Bearer test-access-token").
			Reply(200).
			JSON(`{
			"id": 999,
			"email": "test@example.com",
			"name": "Петренко Петр Петрович",
			"last_name": "Петренко",
			"first_name": "Петр",
			"middle_name": "Петрович",
			"type": "student",
			"student_id": 123,
			"group_id": 50,
			"gender": "male"
		}`)

		userMe, err := client.GetUserMe(t.Context())

		assert.NoError(t, err)
		assert.Equal(t, expectedUserMe, userMe)
	})

	t.Run("http_error", func(t *testing.T) {
		client := ApiClient{
			AccessToken: "test-access-token",
		}

		gock.New(AuthBaseUri).
			Get("/api/user/me").
			MatchHeader("Authorization", "Bearer test-access-token").
			Reply(500)

		userMe, err := client.GetUserMe(t.Context())
		fmt.Println(err.Error())
		assert.Error(t, err)
		assert.Equal(t, "Receive http code: 500", err.Error())
		assert.Empty(t, userMe)
	})

	t.Run("api_error", func(t *testing.T) {
		client := ApiClient{
			AccessToken: "test-access-token",
		}

		gock.New(AuthBaseUri).
			Get("/api/user/me").
			MatchHeader("Authorization", "Bearer test-access-token").
			Reply(402).
			JSON(`{
				"error": "Test error description"
			}`)

		userMe, err := client.GetUserMe(t.Context())
		fmt.Println(err.Error())
		assert.Error(t, err)
		assert.Equal(t, "API error: Test error description", err.Error())
		assert.Empty(t, userMe)
	})

	t.Run("invalid_base_uri", func(t *testing.T) {
		client := ApiClient{
			AccessToken: "test-access-token",
			BaseUri:     "://auth.kneu.edu.ua",
		}

		var userMe UserMeResponse
		var err error
		assert.NotPanics(t, func() {
			userMe, err = client.GetUserMe(t.Context())
		})
		assert.ErrorContains(t, err, "missing protocol scheme")
		assert.Empty(t, userMe)
	})

	t.Run("timeout", func(t *testing.T) {
		server, httpClient := newSlowServer(t, nil)

		client := ApiClient{
			AccessToken: "test-access-token",
			BaseUri:     server.URL,
			HttpClient:  httpClient,
		}

		// The Timeout of HttpClient applies within a longer deadline of ctx.
		ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
		defer cancel()

		userMe, err := client.GetUserMe(ctx)

		assertTimeoutError(t, err)
		assert.Empty(t, userMe)
	})

	t.Run("context_canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		// The caller goes away while KNEU prepares the answer.
		server, httpClient := newSlowServer(t, cancel)
		httpClient.Timeout = DefaultTimeout

		client := ApiClient{
			AccessToken: "test-access-token",
			BaseUri:     server.URL,
			HttpClient:  httpClient,
		}

		userMe, err := client.GetUserMe(ctx)

		assert.ErrorIs(t, err, context.Canceled)
		assert.Empty(t, userMe)
	})

	t.Run("context_canceled_before_request", func(t *testing.T) {
		var requested atomic.Bool
		server, httpClient := newSlowServer(t, func() { requested.Store(true) })

		client := ApiClient{
			AccessToken: "test-access-token",
			BaseUri:     server.URL,
			HttpClient:  httpClient,
		}

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		userMe, err := client.GetUserMe(ctx)

		assert.ErrorIs(t, err, context.Canceled)
		assert.Empty(t, userMe)
		assert.False(t, requested.Load())
	})

	t.Run("context_deadline_before_timeout", func(t *testing.T) {
		server, httpClient := newSlowServer(t, nil)
		httpClient.Timeout = DefaultTimeout

		client := ApiClient{
			AccessToken: "test-access-token",
			BaseUri:     server.URL,
			HttpClient:  httpClient,
		}

		ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
		defer cancel()

		start := time.Now()
		userMe, err := client.GetUserMe(ctx)

		assert.ErrorIs(t, err, context.DeadlineExceeded)
		assertTimeoutError(t, err)
		// The server answers in a second and HttpClient gives up in 10.
		assert.Less(t, time.Since(start), time.Second)
		assert.Empty(t, userMe)
	})

	t.Run("concurrent_requests_with_empty_base_uri", func(t *testing.T) {
		client := ApiClient{
			AccessToken: "test-access-token",
			HttpClient:  &http.Client{Transport: answerOnly(AuthBaseUri+"/api/user/me", `{"id": 999}`)},
		}

		var waitGroup sync.WaitGroup
		for range 8 {
			waitGroup.Go(func() {
				userMe, err := client.GetUserMe(t.Context())

				assert.NoError(t, err)
				assert.Equal(t, uint(999), userMe.Id)
			})
		}
		waitGroup.Wait()

		assert.Empty(t, client.BaseUri)
	})

	t.Run("nil_http_client_uses_default", func(t *testing.T) {
		transport := &stubTransport{statusCode: 200, body: `{"id": 999}`}
		setDefaultHttpClient(t, &http.Client{Transport: transport})

		client := ApiClient{
			AccessToken: "test-access-token",
		}

		userMe, err := client.GetUserMe(t.Context())

		assert.NoError(t, err)
		assert.Equal(t, uint(999), userMe.Id)
		if assert.NotNil(t, transport.request) {
			assert.Equal(t, AuthBaseUri+"/api/user/me", transport.request.URL.String())
			assert.Equal(t, "Bearer test-access-token", transport.request.Header.Get("Authorization"))
		}
	})

	for _, testCase := range []struct {
		name       string
		statusCode int
		body       string
	}{
		{name: "success", statusCode: 200, body: `{"id": 999}`},
		{name: "http_error", statusCode: 500},
		{name: "api_error", statusCode: 402, body: `{"error": "Test error description"}`},
	} {
		t.Run("closes_body_on_"+testCase.name, func(t *testing.T) {
			transport := &stubTransport{statusCode: testCase.statusCode, body: testCase.body}

			client := ApiClient{
				AccessToken: "test-access-token",
				HttpClient:  &http.Client{Transport: transport},
			}

			_, _ = client.GetUserMe(t.Context())

			if assert.NotNil(t, transport.responseBody) {
				assert.True(t, transport.responseBody.closed)
			}
		})
	}
}
