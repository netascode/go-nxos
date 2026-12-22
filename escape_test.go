package nxos

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/tidwall/gjson"
)

// TestUnescapeHTML tests the unescapeHTML function.
func TestUnescapeHTML(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected string
	}{
		{"no escapes", `{"a":"b&c"}`, `{"a":"b&c"}`},
		{"html escapes", `{"a":"x\u0026y\u003cz\u003e\u2028\u2029"}`, "{\"a\":\"x&y<z>\u2028\u2029\"}"},
		{"upper case hex", `{"a":"x\u003Cy\u003E"}`, `{"a":"x<y>"}`},
		{"other escapes kept", `{"a":"\"\\\/\n\u0001\u00e9"}`, `{"a":"\"\\\/\n\u0001\u00e9"}`},
		{"escaped backslash", `{"a":"\\u0026"}`, `{"a":"\\u0026"}`},
		{"escaped backslash before escape", `{"a":"\\\u0026"}`, `{"a":"\\&"}`},
		{"truncated", `\u002`, `\u002`},
		{"trailing backslash", `\`, `\`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.expected, string(unescapeHTML([]byte(c.input))))
		})
	}
}

// TestUnescapeHTMLRoundTrip tests that unescapeHTML keeps the decoded value of strings that Body.Set marshals
// with encoding/json.
func TestUnescapeHTMLRoundTrip(t *testing.T) {
	for _, value := range []string{
		`query-target=subtree&target-subtree-class=l1PhysIf&query-target-filter=eq(l1PhysIf.adminSt,"up")`,
		`a\u0026<b>"c"\`,
		"\\\u2028&\u00e9\"",
	} {
		body := Body{}.Set("a", value).Str
		unescaped := unescapeHTML([]byte(body))
		var decoded map[string]string
		assert.NoError(t, json.Unmarshal(unescaped, &decoded), "%s", unescaped)
		assert.Equal(t, value, decoded["a"])
	}
}

// TestClientUnescapeHTML tests that request bodies are sent without HTML escapes and with a matching
// Content-Length, also when a request is retried.
func TestClientUnescapeHTML(t *testing.T) {
	value := `a&b<c>"d"`
	var received []string
	var failed bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		assert.Equal(t, int64(len(b)), r.ContentLength)
		received = append(received, string(b))
		if r.URL.Path == "/api/mo/retry.json" && !failed {
			failed = true
			w.WriteHeader(503)
			return
		}
		fmt.Fprint(w, `{"imdata":[]}`)
	}))
	defer server.Close()
	client, _ := NewClient(server.URL, "usr", "pwd", true, MaxRetries(1), BackoffMinDelay(0), BackoffMaxDelay(0))
	client.Token = "token"
	client.LastRefresh = time.Now()

	body := Body{}.Set("a.attributes.b", value).Str
	assert.Contains(t, body, `\u0026`)

	_, err := client.Post("url", body)
	assert.NoError(t, err)
	_, err = client.Put("url", body)
	assert.NoError(t, err)
	_, err = client.Post("retry", body)
	assert.NoError(t, err)
	_, err = client.JsonRpc([]string{`show run | include "a&b"`})
	assert.NoError(t, err)

	assert.Len(t, received, 5)
	for _, r := range received[:4] {
		assert.Equal(t, `{"a":{"attributes":{"b":"a&b<c>\"d\""}}}`, r)
	}
	assert.Equal(t, `show run | include "a&b"`, gjson.Get(received[4], "0.params.cmd").Str)
	assert.NotContains(t, received[4], `\u0026`)
}

// TestClientLoginEscaping tests that Client::Login sends credentials with special characters as valid JSON
// without HTML escapes.
func TestClientLoginEscaping(t *testing.T) {
	pwd := `p"w\d&<>`
	var received string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		assert.Equal(t, int64(len(b)), r.ContentLength)
		received = string(b)
		fmt.Fprint(w, `{"imdata":[{"aaaLogin":{"attributes":{"token":"abc"}}}]}`)
	}))
	defer server.Close()
	client, _ := NewClient(server.URL, `us"r`, pwd, true, MaxRetries(0))

	assert.NoError(t, client.Login())
	assert.Equal(t, "abc", client.Token)
	assert.True(t, gjson.Valid(received), received)
	assert.Equal(t, `us"r`, gjson.Get(received, "aaaUser.attributes.name").Str)
	assert.Equal(t, pwd, gjson.Get(received, "aaaUser.attributes.pwd").Str)
	assert.NotContains(t, received, `\u00`)
}
