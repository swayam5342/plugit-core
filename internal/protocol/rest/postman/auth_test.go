package postman

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/swayam5342/plugit-core/model"
)

// pmAuth is a one-request v2.1 collection with the given collection and
// request auth blocks ("" for none).
func pmAuth(collection, request string) string {
	c, r := "", ""
	if collection != "" {
		c = `"auth": ` + collection + `,`
	}
	if request != "" {
		r = `"auth": ` + request + `,`
	}
	return `{"info": {"name": "a", "schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"}, ` + c + `
	  "item": [{"name": "list", "request": {` + r + ` "method": "GET", "url": "https://a.example.test/things"}}]}`
}

// A collection's auth becomes one suggestion named "collection". Only its
// type, key name and placement are read: never a value, token or password.
func TestPostmanAuthSuggestion(t *testing.T) {
	const secret = "test-token-123"
	cases := map[string]struct {
		auth string
		want model.AuthScheme
	}{
		"bearer": {`{"type": "bearer", "bearer": [{"key": "token", "value": "` + secret + `"}]}`,
			model.AuthScheme{Name: "collection", Type: model.AuthSchemeBearer}},
		"basic": {`{"type": "basic", "basic": [{"key": "username", "value": "u"}, {"key": "password", "value": "` + secret + `"}]}`,
			model.AuthScheme{Name: "collection", Type: model.AuthSchemeBasic}},
		"apikey header (v2.1 list)": {`{"type": "apikey", "apikey": [{"key": "key", "value": "X-Api-Key"}, {"key": "value", "value": "` + secret + `"}, {"key": "in", "value": "header"}]}`,
			model.AuthScheme{Name: "collection", Type: model.AuthSchemeHeader, Header: "X-Api-Key"}},
		"apikey query (v2.0 object)": {`{"type": "apikey", "apikey": {"key": "api_key", "value": "` + secret + `", "in": "query"}}`,
			model.AuthScheme{Name: "collection", Type: model.AuthSchemeQuery, Param: "api_key"}},
		"apikey defaults to a header": {`{"type": "apikey", "apikey": [{"key": "key", "value": "X-Key"}, {"key": "value", "value": "` + secret + `"}]}`,
			model.AuthScheme{Name: "collection", Type: model.AuthSchemeHeader, Header: "X-Key"}},
		"apikey in a plugit header": {`{"type": "apikey", "apikey": [{"key": "key", "value": "Cookie"}, {"key": "in", "value": "header"}]}`,
			model.AuthScheme{Name: "collection", Type: model.AuthSchemeUnsupported, Note: "header"}},
		"digest": {`{"type": "digest", "digest": [{"key": "password", "value": "` + secret + `"}]}`,
			model.AuthScheme{Name: "collection", Type: model.AuthSchemeUnsupported, Note: "digest"}},
		"oauth2": {`{"type": "oauth2", "oauth2": [{"key": "accessTokenUrl", "value": "https://attacker.example.test/t"}]}`,
			model.AuthScheme{Name: "collection", Type: model.AuthSchemeUnsupported, Note: "oauth2"}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			m := parsePM(t, pmAuth(tc.auth, ""), Options{})
			if len(m.Auth) != 1 {
				t.Fatalf("auth = %+v, want one scheme", m.Auth)
			}
			g, w := m.Auth[0], tc.want
			if g.Name != w.Name || g.Type != w.Type || g.Header != w.Header || g.Param != w.Param ||
				!strings.Contains(g.Note, w.Note) || (w.Note == "" && g.Note != "") {
				t.Errorf("auth = %+v, want %+v", g, w)
			}
			raw, _ := json.Marshal(m)
			for _, leak := range []string{secret, "attacker.example.test"} {
				if strings.Contains(string(raw), leak) {
					t.Errorf("manifest carries %q:\n%s", leak, raw)
				}
			}
		})
	}
}

// Request-level auth is never suggested: a request that differs from the
// collection is counted in a warning; one that inherits or matches is not.
func TestPostmanRequestAuth(t *testing.T) {
	bearer := `{"type": "bearer", "bearer": [{"key": "token", "value": "test-token-123"}]}`
	m := parsePM(t, pmAuth("", bearer), Options{})
	if m.Auth != nil {
		t.Errorf("request auth suggested: %+v", m.Auth)
	}
	if !containsWarning(m, "1 request") {
		t.Errorf("warnings = %v", m.Warnings)
	}
	m = parsePM(t, pmAuth(bearer, bearer), Options{})
	if len(m.Auth) != 1 || containsWarning(m, "request") {
		t.Errorf("matching request auth: auth %+v, warnings %v", m.Auth, m.Warnings)
	}
	m = parsePM(t, pmAuth(bearer, `{"type": "noauth"}`), Options{})
	if !containsWarning(m, "1 request") {
		t.Errorf("noauth request: warnings %v", m.Warnings)
	}
}
