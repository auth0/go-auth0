package authentication

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"gopkg.in/dnaeon/go-vcr.v3/cassette"
)

func TestRedactCIBALoginHint(t *testing.T) {
	t.Setenv("AUTH0_CIBA_ISSUER", "https://my-tenant.eu.auth0.com/")
	t.Setenv("AUTH0_CIBA_USER_ID", "auth0|real-user")

	i := &cassette.Interaction{
		Request: cassette.Request{
			Host:    "my-tenant.eu.auth0.com",
			URL:     "https://my-tenant.eu.auth0.com/bc-authorize",
			Headers: http.Header{"Content-Type": {"application/x-www-form-urlencoded"}},
			Form: url.Values{
				"login_hint": {`{"format":"iss_sub","iss":"https://my-tenant.eu.auth0.com/","sub":"auth0|real-user"}`},
			},
		},
		Response: cassette.Response{
			Body: `{"iss":"https://my-tenant.eu.auth0.com/"}`,
		},
	}

	redactCIBALoginHint(i)

	assert.Equal(t, "https://my-tenant.eu.auth0.com/bc-authorize", i.Request.URL, "request URL must be left for redactDomain")
	assert.Contains(t, i.Request.Form.Get("login_hint"), recordingsCIBAIssuer)
	assert.Contains(t, i.Request.Form.Get("login_hint"), recordingsCIBAUserID)
	assert.NotContains(t, i.Request.Form.Get("login_hint"), "real-user")
	assert.Contains(t, i.Request.Body, "login_hint=")
	assert.NotContains(t, i.Request.Body, "my-tenant")
	assert.Equal(t, `{"iss":"`+recordingsCIBAIssuer+`"}`, i.Response.Body)

	redactDomain(i, "my-tenant.eu.auth0.com")

	assert.Equal(t, "https://"+recordingsDomain+"/bc-authorize", i.Request.URL)
	assert.Equal(t, recordingsDomain, i.Request.Host)
}
