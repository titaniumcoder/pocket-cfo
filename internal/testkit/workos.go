package testkit

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
)

// workosStub answers instead of the real WorkOS.
type workosStub struct {
	user    map[string]any
	refuses atomic.Bool
}

func (w *workosStub) RoundTrip(r *http.Request) (*http.Response, error) {
	if w.refuses.Load() {
		return &http.Response{StatusCode: http.StatusBadRequest, Status: "400 Bad Request", Body: http.NoBody, Request: r}, nil
	}
	token := base64.RawURLEncoding.EncodeToString([]byte(`{"iss":"https://api.workos.com/user_management/client_test","sub":"user_01TEST","sid":"session_01TEST","exp":1767225600}`))
	body, err := json.Marshal(map[string]any{
		"user":                  w.user,
		"authentication_method": "GoogleOAuth",
		"access_token":          "e30." + token + ".signature",
	})
	if err != nil {
		return nil, err
	}
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(string(body))), Request: r}, nil
}
