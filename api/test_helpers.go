package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/dannyvelas/parkspot-backend/app"
	"github.com/dannyvelas/parkspot-backend/models"
)

// adminActor is used by this package's test suites to seed/tear down
// fixtures through the real app.*Service API without exercising authz
// itself: admin has unrestricted (Any) access to every resource. See
// authz/authz.go.
var adminActor = app.AccessPayload{Role: models.AdminRole}

func authenticatedReq[T, U any](method, url, accessToken string, requestBody *T) (parsedResp U, err error) {
	requestBytes := []byte{}
	if requestBody != nil {
		requestBytes, err = json.Marshal(requestBody)
		if err != nil {
			return parsedResp, fmt.Errorf("error marshalling: %v", err)
		}
	}

	request, err := http.NewRequest(method, url, bytes.NewBuffer(requestBytes))
	if err != nil {
		return parsedResp, err
	}
	request.Header.Add("Authorization", "Bearer "+accessToken)

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return parsedResp, err
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK {
		bodyBytes, err := io.ReadAll(response.Body)
		if err != nil {
			return parsedResp, fmt.Errorf("error reading response after non-200 status code, %d: %v", response.StatusCode, err)
		}

		if response.StatusCode == 405 {
			return parsedResp, fmt.Errorf("%d: Method Not Allowed", response.StatusCode)
		}

		return parsedResp, fmt.Errorf("%d: %s", response.StatusCode, string(bodyBytes))
	}

	if err := json.NewDecoder(response.Body).Decode(&parsedResp); err != nil {
		return parsedResp, fmt.Errorf("error decoding response: %v", err)
	}

	return parsedResp, nil
}
