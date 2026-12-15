package kneu

import (
	"errors"
	"net/http"
	"strconv"
)

type ApiClientInterface interface {
	GetUserMe() (response UserMeResponse, err error)
}

type ApiClient struct {
	AccessToken string
	BaseUri     string
	// HttpClient sends the requests; nil means DefaultHttpClient.
	HttpClient *http.Client
}

type apiErrorResponse struct {
	Error string `json:"error"`
}

type UserMeResponse struct {
	Id         uint   `json:"id"`
	Email      string `json:"email"`
	Name       string `json:"name"`
	LastName   string `json:"last_name"`
	FirstName  string `json:"first_name"`
	MiddleName string `json:"middle_name"`
	Type       string `json:"type"`

	StudentId uint   `json:"student_id"`
	GroupId   uint   `json:"group_id"`
	Gender    string `json:"gender"`

	TeacherId    uint `json:"teacher_id"`
	DepartmentId uint `json:"department_id"`
}

func (client *ApiClient) doRequest(requestUri string, responseInterface any) error {
	var response *http.Response

	if client.BaseUri == "" {
		client.BaseUri = AuthBaseUri
	}

	request, err := http.NewRequest(http.MethodGet, client.BaseUri+"/api/"+requestUri, nil)

	if err == nil {
		request.Header.Set("Authorization", "Bearer "+client.AccessToken)
		response, err = httpClientOrDefault(client.HttpClient).Do(request)

		if err == nil {
			defer response.Body.Close()
		}

		if err == nil && response.StatusCode != 200 {
			errorResponse := apiErrorResponse{}
			err = unmarshalResponse(response, &errorResponse)
			if err == nil {
				err = errors.New("API error: " + errorResponse.Error)
			} else {
				err = errors.New("Receive http code: " + strconv.Itoa(response.StatusCode))
			}
		}
	}

	if err == nil {
		err = unmarshalResponse(response, &responseInterface)
	}

	return err
}

func (client *ApiClient) GetUserMe() (response UserMeResponse, err error) {
	err = client.doRequest("user/me", &response)
	return
}
