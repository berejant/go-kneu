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
tokenResponse, err := oauthClient.GetOauthToken(redirectUri, code)

apiClient := &kneu.ApiClient{AccessToken: tokenResponse.AccessToken}
userMe, err := apiClient.GetUserMe()
```

`BaseUri` of both clients defaults to `kneu.AuthBaseUri`.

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
