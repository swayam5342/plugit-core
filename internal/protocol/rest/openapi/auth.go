package openapi

import (
	"cmp"
	"slices"
	"strings"

	"github.com/pb33f/libopenapi/datamodel/high/base"
	v2 "github.com/pb33f/libopenapi/datamodel/high/v2"
	v3 "github.com/pb33f/libopenapi/datamodel/high/v3"
	"github.com/pb33f/libopenapi/datamodel/low"
	"github.com/pb33f/libopenapi/orderedmap"

	"github.com/swayam5342/plugit-core/internal/protocol/rest/restutil"
	"github.com/swayam5342/plugit-core/model"
)

// v3Auth turns components.securitySchemes into auth suggestions. Only how a
// credential is sent is read: never a URL (token, authorization, OpenID).
func (b *builder) v3Auth(doc *v3.Document) {
	if doc.Components == nil || doc.Components.SecuritySchemes == nil {
		return
	}
	declared := map[string]*v3.SecurityScheme{}
	for p := doc.Components.SecuritySchemes.First(); p != nil; p = p.Next() {
		if p.Value() != nil {
			declared[p.Key()] = p.Value()
		}
	}
	var order []string
	if lc := doc.Components.GoLow(); lc != nil {
		order = sourceOrder(lc.SecuritySchemes.Value)
	}
	var out []model.AuthScheme
	for _, name := range securityOrder(doc.Security, order) {
		if s := declared[name]; s != nil {
			out = append(out, v3Scheme(name, s))
		}
	}
	b.SetAuth(out)
}

func v3Scheme(name string, s *v3.SecurityScheme) model.AuthScheme {
	switch strings.ToLower(s.Type) {
	case "http":
		return restutil.HTTPScheme(name, s.Scheme)
	case "apikey":
		return restutil.APIKeyScheme(name, s.In, s.Name)
	case "oauth2":
		var flows []string
		if f := s.Flows; f != nil {
			for _, fl := range []struct {
				on   bool
				name string
			}{
				{f.ClientCredentials != nil, "client_credentials"}, {f.Device != nil, "device_code"},
				{f.AuthorizationCode != nil, "authorization_code"}, {f.Implicit != nil, "implicit"}, {f.Password != nil, "password"},
			} {
				if fl.on {
					flows = append(flows, fl.name)
				}
			}
		}
		return restutil.OAuth2Scheme(name, flows)
	case "openidconnect":
		return restutil.UnsupportedScheme(name, "openIdConnect: plugit doesn't do OpenID Connect discovery")
	case "mutualtls":
		return restutil.UnsupportedScheme(name, "mutualTLS: plugit doesn't send client certificates")
	}
	return restutil.UnsupportedScheme(name, "unknown scheme type")
}

// v2Auth turns Swagger 2.0 securityDefinitions into auth suggestions.
func (b *builder) v2Auth(doc *v2.Swagger) {
	if doc.SecurityDefinitions == nil || doc.SecurityDefinitions.Definitions == nil {
		return
	}
	declared := map[string]*v2.SecurityScheme{}
	for p := doc.SecurityDefinitions.Definitions.First(); p != nil; p = p.Next() {
		if p.Value() != nil {
			declared[p.Key()] = p.Value()
		}
	}
	var order []string
	if ld := doc.SecurityDefinitions.GoLow(); ld != nil {
		order = sourceOrder(ld.Definitions)
	}
	var out []model.AuthScheme
	for _, name := range securityOrder(doc.Security, order) {
		if s := declared[name]; s != nil {
			out = append(out, v2Scheme(name, s))
		}
	}
	b.SetAuth(out)
}

var v2Flows = map[string]string{"application": "client_credentials", "accesscode": "authorization_code", "implicit": "implicit", "password": "password"}

func v2Scheme(name string, s *v2.SecurityScheme) model.AuthScheme {
	switch strings.ToLower(s.Type) {
	case "basic":
		return restutil.HTTPScheme(name, "basic")
	case "apikey":
		return restutil.APIKeyScheme(name, s.In, s.Name)
	case "oauth2":
		var flows []string
		if f, ok := v2Flows[strings.ToLower(s.Flow)]; ok {
			flows = []string{f}
		}
		return restutil.OAuth2Scheme(name, flows)
	}
	return restutil.UnsupportedScheme(name, "unknown scheme type")
}

// sourceOrder lists m's keys in the order the source declares them.
// libopenapi may fill its maps concurrently (Swagger 2.0 security
// definitions do), so their own order can change from run to run.
func sourceOrder[V any](m *orderedmap.Map[low.KeyReference[string], V]) []string {
	type key struct {
		name      string
		line, col int
	}
	var keys []key
	for p := m.First(); p != nil; p = p.Next() {
		k := key{name: p.Key().Value}
		if n := p.Key().KeyNode; n != nil {
			k.line, k.col = n.Line, n.Column
		}
		keys = append(keys, k)
	}
	slices.SortStableFunc(keys, func(a, b key) int {
		return cmp.Or(cmp.Compare(a.line, b.line), cmp.Compare(a.col, b.col), strings.Compare(a.name, b.name))
	})
	out := make([]string, len(keys))
	for i, k := range keys {
		out[i] = k.name
	}
	return out
}

// securityOrder lists scheme names most likely first: those the top-level
// security requirements name, in order, then the rest as declared. Names
// are not checked against declared; callers look each one up.
func securityOrder(reqs []*base.SecurityRequirement, declared []string) []string {
	seen := map[string]bool{}
	var out []string
	add := func(n string) {
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	for _, r := range reqs {
		if r == nil || r.Requirements == nil {
			continue
		}
		for p := r.Requirements.First(); p != nil; p = p.Next() {
			add(p.Key())
		}
	}
	for _, n := range declared {
		add(n)
	}
	return out
}
