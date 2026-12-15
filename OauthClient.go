package kneu

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

type OauthClientInterface interface {
	GetOauthUrl(redirectUri string, state string) string
	GetOauthToken(ctx context.Context, redirectUri string, code string) (tokenResponse OauthTokenResponse, err error)
}

type OauthClient struct {
	ClientId     uint
	ClientSecret string
	BaseUri      string
	// HttpClient sends the requests; nil means DefaultHttpClient.
	HttpClient *http.Client
}

type OauthTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
	UserId      uint   `json:"user_id"`
}

type oauthErrorResponse struct {
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}

func (client *OauthClient) GetOauthUrl(redirectUri string, state string) string {
	return baseUriOrDefault(client.BaseUri) +
		"/oauth?response_type=code" +
		"&client_id=" + strconv.FormatUint(uint64(client.ClientId), 10) +
		"&redirect_uri=" + url.QueryEscape(redirectUri) +
		"&state=" + url.QueryEscape(state)
}

// GetOauthToken exchanges the code of the OAuth redirect for an access token.
// Cancelling ctx, or its deadline, stops the request; the Timeout of
// HttpClient still applies.
func (client *OauthClient) GetOauthToken(ctx context.Context, redirectUri string, code string) (tokenResponse OauthTokenResponse, err error) {
	var request *http.Request
	var response *http.Response

	postData := "client_id=" + strconv.FormatUint(uint64(client.ClientId), 10) +
		"&client_secret=" + url.QueryEscape(client.ClientSecret) +
		"&code=" + url.QueryEscape(code) +
		"&redirect_uri=" + url.QueryEscape(redirectUri) +
		"&grant_type=authorization_code"

	request, err = http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		baseUriOrDefault(client.BaseUri)+"/oauth/token",
		strings.NewReader(postData),
	)

	if err == nil {
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		response, err = httpClientOrDefault(client.HttpClient).Do(request)

		if err == nil {
			defer response.Body.Close()
		}

		if err == nil && response.StatusCode != 200 {
			errorResponse := oauthErrorResponse{}
			err = unmarshalResponse(response, &errorResponse)
			if err == nil {
				err = errors.New(errorResponse.Error + ": " + errorResponse.ErrorDescription)
			} else {
				err = errors.New("Receive http code: " + strconv.Itoa(response.StatusCode))
			}
		}
	}

	if err == nil {
		err = unmarshalResponse(response, &tokenResponse)
	}

	return
}
