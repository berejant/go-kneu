package kneu

import (
	"encoding/json"
	"io"
	"net/http"
	"time"
)

const AuthBaseUri = "https://auth.kneu.edu.ua"

// DefaultTimeout limits each request of DefaultHttpClient: connecting, waiting
// for the response and reading its body.
const DefaultTimeout = 10 * time.Second

// DefaultHttpClient sends the requests of an ApiClient or OauthClient whose
// HttpClient is nil. Its Transport is nil, so it uses http.DefaultTransport.
var DefaultHttpClient = &http.Client{Timeout: DefaultTimeout}

// baseUriOrDefault returns baseUri, or AuthBaseUri when it is empty. The clients
// call it instead of setting their empty BaseUri, which raced when one client
// served concurrent requests.
func baseUriOrDefault(baseUri string) string {
	if baseUri != "" {
		return baseUri
	}
	return AuthBaseUri
}

func httpClientOrDefault(httpClient *http.Client) *http.Client {
	if httpClient != nil {
		return httpClient
	}
	return DefaultHttpClient
}

func unmarshalResponse(response *http.Response, v any) error {
	body, err := io.ReadAll(response.Body)
	if err == nil {
		err = json.Unmarshal(body, &v)
	}
	return err
}
