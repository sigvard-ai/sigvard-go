package sigvard

import "strings"

// joinNames joins the names of the fields a call lacks, for its refusal's text.
func joinNames(names []string) string {
	return strings.Join(names, ", ")
}
