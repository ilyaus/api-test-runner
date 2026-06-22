package interpolate

import "regexp"

var variableRe = regexp.MustCompile(`\{([A-Za-z_][A-Za-z0-9_]*)\}`)

// Variables returns the distinct {NAME} runtime-variable token names referenced
// in s (FR-017). Names are returned in first-seen order.
func Variables(s string) []string {
	var names []string
	seen := map[string]bool{}
	for _, m := range variableRe.FindAllStringSubmatch(s, -1) {
		name := m[1]
		if !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
	}
	return names
}

// Vars replaces every {NAME} runtime token in s with the value returned by get.
// Tokens whose name get cannot resolve are left intact and reported (in
// first-seen order) so callers can skip the dependent scenario (FR-021).
func Vars(s string, get func(name string) (string, bool)) (result string, missing []string) {
	seen := map[string]bool{}
	result = variableRe.ReplaceAllStringFunc(s, func(tok string) string {
		name := tok[1 : len(tok)-1]
		if v, ok := get(name); ok {
			return v
		}
		if !seen[name] {
			seen[name] = true
			missing = append(missing, name)
		}
		return tok
	})
	return result, missing
}
