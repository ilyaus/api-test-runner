// Package auth holds the runtime authentication configuration: a flat map of
// placeholder name to literal value. A scenario header value <NAME> resolves to
// the value of key NAME (verified present), substituted verbatim and included in
// the report. v1 supplies literal values only.
package auth

// AuthConfig is a flat map of placeholder name to literal value.
type AuthConfig struct {
	Values map[string]string
}

// Get returns the literal value for a placeholder name and whether it exists.
func (a AuthConfig) Get(name string) (string, bool) {
	if a.Values == nil {
		return "", false
	}
	v, ok := a.Values[name]
	return v, ok
}

// Len reports how many named values are configured.
func (a AuthConfig) Len() int { return len(a.Values) }
