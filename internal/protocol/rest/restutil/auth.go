package restutil

import (
	"fmt"
	"strings"

	"github.com/swayam5342/plugit-core/internal/naming"
	"github.com/swayam5342/plugit-core/internal/schema"
	"github.com/swayam5342/plugit-core/model"
)

// maxAuthSchemes caps a source's auth suggestions: a real API declares a
// handful, and the user picks from them.
const maxAuthSchemes = 16

// SetAuth sets the manifest's auth suggestions, most likely first. Names and
// notes are cleaned; past maxAuthSchemes the rest are dropped with a warning.
func (b *Builder) SetAuth(schemes []model.AuthScheme) {
	if len(schemes) == 0 {
		return
	}
	if n := len(schemes) - maxAuthSchemes; n > 0 {
		b.Warn(fmt.Sprintf("%d more auth schemes dropped: plugit keeps the first %d", n, maxAuthSchemes))
		schemes = schemes[:maxAuthSchemes]
	}
	for i := range schemes {
		schemes[i].Name = naming.CleanText(schemes[i].Name, 64)
		schemes[i].Note = naming.CleanText(schemes[i].Note, 200)
	}
	b.M.Auth = schemes
}

// APIKeyScheme is an API key the source sends in a header or a query
// parameter called key. A name that isn't a valid token, or a header plugit
// sets itself (Cookie, Host, Proxy-*, hop-by-hop), makes it unsupported.
// Authorization is allowed: some APIs take a raw key there.
func APIKeyScheme(name, in, key string) model.AuthScheme {
	switch strings.ToLower(in) {
	case "header":
		if !ValidCookieName(key) || (schema.IsForbiddenHeader(key) && !strings.EqualFold(key, "Authorization")) {
			return UnsupportedScheme(name, "API key in a header plugit can't send a credential in")
		}
		return model.AuthScheme{Name: name, Type: model.AuthSchemeHeader, Header: key}
	case "query":
		if !ValidCookieName(key) {
			return UnsupportedScheme(name, "API key with an invalid query parameter name")
		}
		return model.AuthScheme{Name: name, Type: model.AuthSchemeQuery, Param: key}
	case "cookie":
		return UnsupportedScheme(name, "API key in a cookie")
	}
	return UnsupportedScheme(name, "API key in an unknown place")
}

// HTTPScheme is an HTTP auth scheme (bearer, basic, or one plugit lacks).
func HTTPScheme(name, scheme string) model.AuthScheme {
	switch strings.ToLower(scheme) {
	case "bearer":
		return model.AuthScheme{Name: name, Type: model.AuthSchemeBearer}
	case "basic":
		return model.AuthScheme{Name: name, Type: model.AuthSchemeBasic}
	}
	return UnsupportedScheme(name, "HTTP "+naming.CleanText(strings.ToLower(scheme), 20)+" auth")
}

// OAuth2Scheme is an OAuth2 scheme offering flows (client_credentials,
// device_code, authorization_code, implicit, password). The first flow
// plugit has wins; its URLs never come from the source.
func OAuth2Scheme(name string, flows []string) model.AuthScheme {
	for _, f := range flows {
		if f == "client_credentials" || f == "device_code" {
			return model.AuthScheme{Name: name, Type: model.AuthSchemeOAuth2, Flow: f}
		}
	}
	if len(flows) == 0 {
		return UnsupportedScheme(name, "OAuth2 with no flow")
	}
	labels := make([]string, len(flows))
	for i, f := range flows {
		labels[i] = strings.ReplaceAll(f, "_", " ")
	}
	return UnsupportedScheme(name, "OAuth2 "+strings.Join(labels, ", ")+" flow (plugit has client credentials and device code)")
}

// UnsupportedScheme is a scheme plugit can't send, with why.
func UnsupportedScheme(name, note string) model.AuthScheme {
	return model.AuthScheme{Name: name, Type: model.AuthSchemeUnsupported, Note: note}
}
