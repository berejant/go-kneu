[![Test](https://github.com/berejant/go-kneu/actions/workflows/test.yaml/badge.svg)](https://github.com/berejant/go-kneu/actions/workflows/test.yaml)
[![codecov](https://codecov.io/gh/berejant/go-kneu/branch/main/graph/badge.svg?token=H5FUKIITQJ)](https://codecov.io/gh/berejant/go-kneu)

# go-kneu

Go client of the OAuth and the API of KNEU (`https://auth.kneu.edu.ua`).

```go
oauthClient := &kneu.OauthClient{
	ClientId:     clientId,
	ClientSecret: clientSecret,
}
redirectUrl := oauthClient.GetOauthUrl(redirectUri, state)
tokenResponse, err := oauthClient.GetOauthToken(ctx, redirectUri, code)

apiClient := &kneu.ApiClient{AccessToken: tokenResponse.AccessToken}
userMe, err := apiClient.GetUserMe(ctx)
```

`BaseUri` of both clients defaults to `kneu.AuthBaseUri`. The clients do not
change their fields, so one client can serve concurrent requests.

## Context

`GetOauthToken` and `GetUserMe` send their request with `ctx`: when `ctx` is
cancelled or its deadline passes, the request stops, and
`errors.Is(err, context.Canceled)` (or `context.DeadlineExceeded`) holds for
the error it returns. In an HTTP handler pass the context of the incoming
request, so a visitor who goes away stops the call to KNEU:

```go
tokenResponse, err := oauthClient.GetOauthToken(request.Context(), redirectUri, code)
```

The timeout of the HTTP client (below) applies as well: the request stops at
whichever comes first.

### Upgrading from v0.1

v0.2.0 changed the interfaces: `GetOauthToken` of `OauthClient` and
`OauthClientInterface`, and `GetUserMe` of `ApiClient` and
`ApiClientInterface`, take a `context.Context` as their first argument, and so
do the mocks in `mocks/`. Pass the context of the caller (or
`context.Background()` where there is none), and match it in mock expectations,
for example with `mock.Anything`:

```go
oauthClientMock.On("GetOauthToken", mock.Anything, redirectUri, code).Return(tokenResponse, nil)
apiClientMock.On("GetUserMe", mock.Anything).Return(userMe, nil)
```

`GetOauthUrl` is unchanged.

## HTTP client and timeout

`ApiClient` and `OauthClient` send their requests with the `*http.Client` in
their `HttpClient` field. When it is nil, they use `kneu.DefaultHttpClient`:
its `Timeout` is `kneu.DefaultTimeout` (10 seconds) and its `Transport` is nil,
so requests go through `http.DefaultTransport` (and HTTP mocks that replace it,
like gock, keep working).

The timeout covers the whole request: connecting, waiting for the response and
reading its body. A request that takes longer fails with an error whose
`Timeout()` (of `net.Error`) is true. To change the timeout or the transport,
set `HttpClient`:

```go
apiClient := &kneu.ApiClient{
	AccessToken: tokenResponse.AccessToken,
	HttpClient:  &http.Client{Timeout: 5 * time.Second},
}
```
