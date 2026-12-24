package postman

import (
	"cmp"
	"encoding/json"
	"strings"

	"github.com/swayam5342/plugit-core/internal/naming"
	"github.com/swayam5342/plugit-core/internal/protocol/rest/restutil"
	"github.com/swayam5342/plugit-core/model"
)

// pmAuthKind is what a Postman auth block says.
type pmAuthKind int

const (
	pmInherit pmAuthKind = iota // absent, null or "inherit": the parent's auth applies
	pmNoAuth                    // "noauth": no credential
	pmHasAuth                   // a scheme
)

// pmAuthScheme reads a Postman auth block: its type and, for an API key, the
// key's name and placement. A value, token or password is never decoded.
func pmAuthScheme(raw json.RawMessage) (model.AuthScheme, pmAuthKind) {
	const name = "collection"
	if len(raw) == 0 || string(raw) == "null" {
		return model.AuthScheme{}, pmInherit
	}
	var a struct {
		Type   string          `json:"type"`
		APIKey json.RawMessage `json:"apikey"`
	}
	if err := json.Unmarshal(raw, &a); err != nil {
		return restutil.UnsupportedScheme(name, "unreadable Postman auth block"), pmHasAuth
	}
	switch t := strings.ToLower(a.Type); t {
	case "", "inherit":
		return model.AuthScheme{}, pmInherit
	case "noauth":
		return model.AuthScheme{}, pmNoAuth
	case "bearer", "basic":
		return restutil.HTTPScheme(name, t), pmHasAuth
	case "apikey":
		key, in := pmAPIKey(a.APIKey)
		return restutil.APIKeyScheme(name, cmp.Or(in, "header"), key), pmHasAuth // Postman's default is a header
	default:
		return restutil.UnsupportedScheme(name, "Postman "+naming.CleanText(t, 20)+" auth"), pmHasAuth
	}
}

// pmAPIKey is an apikey block's key name and placement, from the v2.1 list
// of {key, value} entries or the v2.0 object. Only the "key" and "in"
// entries are decoded; the "value" entry holds the credential.
func pmAPIKey(raw json.RawMessage) (key, in string) {
	var list []struct {
		Key   string          `json:"key"`
		Value json.RawMessage `json:"value"`
	}
	if json.Unmarshal(raw, &list) == nil {
		for _, kv := range list {
			switch kv.Key {
			case "key":
				_ = json.Unmarshal(kv.Value, &key)
			case "in":
				_ = json.Unmarshal(kv.Value, &in)
			}
		}
		return key, in
	}
	var obj struct {
		Key string `json:"key"`
		In  string `json:"in"`
	}
	_ = json.Unmarshal(raw, &obj)
	return obj.Key, obj.In
}

// differs reports whether a request's auth block differs from the
// collection's: such requests are counted in a warning, never suggested.
func (p *pmWalk) differs(raw json.RawMessage) bool {
	s, kind := pmAuthScheme(raw)
	switch kind {
	case pmInherit:
		return false
	case pmNoAuth:
		return p.colAuth != nil
	}
	return p.colAuth == nil || s != *p.colAuth
}
