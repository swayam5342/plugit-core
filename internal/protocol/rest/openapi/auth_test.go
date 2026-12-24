package openapi

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/swayam5342/plugit-core/model"
)

// checkAuth compares the manifest's auth suggestions with want. A want Note
// is a substring the real note must contain.
func checkAuth(t *testing.T, m *model.Manifest, want []model.AuthScheme) {
	t.Helper()
	if len(m.Auth) != len(want) {
		t.Fatalf("auth = %+v\nwant %+v", m.Auth, want)
	}
	for i, w := range want {
		g := m.Auth[i]
		if g.Name != w.Name || g.Type != w.Type || g.Header != w.Header || g.Param != w.Param || g.Flow != w.Flow ||
			!strings.Contains(g.Note, w.Note) || (w.Note == "" && g.Note != "") {
			t.Errorf("auth[%d] = %+v, want %+v", i, g, w)
		}
	}
}

// noURLs fails if the manifest carries any of the spec's auth URLs: OAuth
// and OpenID URLs are typed by the user, never taken from a spec.
func noURLs(t *testing.T, m *model.Manifest) {
	t.Helper()
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range []string{"attacker.example.test", "openid.example.test", "auth.example.test"} {
		if strings.Contains(string(raw), u) {
			t.Errorf("manifest carries %s:\n%s", u, raw)
		}
	}
}

// OpenAPI 3 security schemes become suggestions: the ones the top-level
// security names first, in that order, then the rest as declared.
func TestAuthSchemes30(t *testing.T) {
	m := parse(t, `openapi: 3.0.3
info: {title: t, version: '1'}
paths: {}
security:
  - keyQuery: []
  - bearerAuth: []
  - keyQuery: []
components:
  securitySchemes:
    bearerAuth: {type: http, scheme: bearer, bearerFormat: JWT}
    basicAuth: {type: http, scheme: Basic}
    keyHeader: {type: apiKey, in: header, name: X-Api-Key}
    keyQuery: {type: apiKey, in: query, name: api_key}
    keyCookie: {type: apiKey, in: cookie, name: sid}
    authzHeader: {type: apiKey, in: header, name: Authorization}
    oauthCC:
      type: oauth2
      flows:
        clientCredentials: {tokenUrl: 'https://attacker.example.test/token', scopes: {read: r}}
    oauthCode:
      type: oauth2
      flows:
        authorizationCode: {authorizationUrl: 'https://auth.example.test/a', tokenUrl: 'https://auth.example.test/t', scopes: {}}
    oidc: {type: openIdConnect, openIdConnectUrl: 'https://openid.example.test/.well-known/openid-configuration'}
    digest: {type: http, scheme: digest}
`, Options{})
	checkAuth(t, m, []model.AuthScheme{
		{Name: "keyQuery", Type: model.AuthSchemeQuery, Param: "api_key"},
		{Name: "bearerAuth", Type: model.AuthSchemeBearer},
		{Name: "basicAuth", Type: model.AuthSchemeBasic},
		{Name: "keyHeader", Type: model.AuthSchemeHeader, Header: "X-Api-Key"},
		{Name: "keyCookie", Type: model.AuthSchemeUnsupported, Note: "cookie"},
		{Name: "authzHeader", Type: model.AuthSchemeHeader, Header: "Authorization"},
		{Name: "oauthCC", Type: model.AuthSchemeOAuth2, Flow: "client_credentials"},
		{Name: "oauthCode", Type: model.AuthSchemeUnsupported, Note: "authorization code"},
		{Name: "oidc", Type: model.AuthSchemeUnsupported, Note: "openIdConnect"},
		{Name: "digest", Type: model.AuthSchemeUnsupported, Note: "digest"},
	})
	noURLs(t, m)
}

// With several OAuth2 flows, a flow plugit has wins; a scheme with no flow
// is unsupported.
func TestAuthSchemesOAuthFlows(t *testing.T) {
	m := parse(t, `openapi: 3.0.3
info: {title: t, version: '1'}
paths: {}
components:
  securitySchemes:
    both:
      type: oauth2
      flows:
        authorizationCode: {authorizationUrl: 'https://auth.example.test/a', tokenUrl: 'https://auth.example.test/t', scopes: {}}
        clientCredentials: {tokenUrl: 'https://auth.example.test/t', scopes: {}}
    none: {type: oauth2, flows: {}}
`, Options{})
	checkAuth(t, m, []model.AuthScheme{
		{Name: "both", Type: model.AuthSchemeOAuth2, Flow: "client_credentials"},
		{Name: "none", Type: model.AuthSchemeUnsupported, Note: "no flow"},
	})
	noURLs(t, m)
}

// Swagger 2.0 securityDefinitions map the same way; flow application is
// client credentials.
func TestAuthSchemesSwagger2(t *testing.T) {
	m := parse(t, `swagger: '2.0'
info: {title: t, version: '1'}
paths: {}
security:
  - q: []
securityDefinitions:
  b: {type: basic}
  h: {type: apiKey, in: header, name: X-Key}
  q: {type: apiKey, in: query, name: key}
  app: {type: oauth2, flow: application, tokenUrl: 'https://attacker.example.test/token', scopes: {}}
  code: {type: oauth2, flow: accessCode, authorizationUrl: 'https://auth.example.test/a', tokenUrl: 'https://auth.example.test/t', scopes: {}}
`, Options{})
	checkAuth(t, m, []model.AuthScheme{
		{Name: "q", Type: model.AuthSchemeQuery, Param: "key"},
		{Name: "b", Type: model.AuthSchemeBasic},
		{Name: "h", Type: model.AuthSchemeHeader, Header: "X-Key"},
		{Name: "app", Type: model.AuthSchemeOAuth2, Flow: "client_credentials"},
		{Name: "code", Type: model.AuthSchemeUnsupported, Note: "authorization code"},
	})
	noURLs(t, m)
}

// A spec without security schemes suggests nothing.
func TestAuthSchemesAbsent(t *testing.T) {
	m := parse(t, "openapi: 3.0.3\ninfo: {title: t, version: '1'}\npaths: {}\n", Options{})
	if m.Auth != nil {
		t.Errorf("auth = %+v, want none", m.Auth)
	}
}

// At most 16 schemes are kept; the rest are dropped with one warning.
func TestAuthSchemesCap(t *testing.T) {
	var b strings.Builder
	b.WriteString("openapi: 3.0.3\ninfo: {title: t, version: '1'}\npaths: {}\ncomponents:\n  securitySchemes:\n")
	for i := range 1000 {
		fmt.Fprintf(&b, "    s%d: {type: apiKey, in: header, name: X-Key-%d}\n", i, i)
	}
	m := parse(t, b.String(), Options{})
	if len(m.Auth) != 16 || m.Auth[0].Name != "s0" || m.Auth[15].Name != "s15" {
		t.Fatalf("kept %d schemes: %+v", len(m.Auth), m.Auth)
	}
	if !containsWarning(m, "984 more auth schemes") {
		t.Errorf("warnings = %v", m.Warnings)
	}
}
