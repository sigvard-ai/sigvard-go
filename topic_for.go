package sigvard

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	topicPlaceholder = regexp.MustCompile(`\{([A-Za-z0-9]+)\}`)
	guidPattern      = regexp.MustCompile(`^[0-9a-fA-F]{8}-?[0-9a-fA-F]{4}-?[0-9a-fA-F]{4}-?[0-9a-fA-F]{4}-?[0-9a-fA-F]{12}$`)
)

// topicFor answers the wire topic of a pattern: each {name} takes the next id in order, written as the hubs write ids
// (a dashed GUID becomes 32 lowercase hex digits). {org} takes the key's organization when the ids given are one fewer
// than the placeholders. A #hub suffix is dropped.
func topicFor(pattern TopicPattern, ids []string, organizationID string) (string, error) {
	bare, _, _ := strings.Cut(string(pattern), "#")
	var names []string
	for _, match := range topicPlaceholder.FindAllStringSubmatch(bare, -1) {
		names = append(names, match[1])
	}
	fillOrganization := len(ids) == len(names)-1 && containsString(names, "org")
	if !fillOrganization && len(ids) != len(names) {
		list := strings.Join(names, ", ")
		if list == "" {
			list = "none"
		}
		return "", invalid("The topic " + string(pattern) + " takes " + strconv.Itoa(len(names)) + " id(s): " + list + ".")
	}
	if fillOrganization && organizationID == "" {
		return "", invalid("The topic " + string(pattern) + " needs the organization: pass its id, or call WhoAmI first.")
	}
	next := 0
	var failure error
	topic := topicPlaceholder.ReplaceAllStringFunc(bare, func(match string) string {
		name := match[1 : len(match)-1]
		value := organizationID
		if name != "org" || !fillOrganization {
			value = ids[next]
			next++
		}
		if value == "" || strings.Contains(value, ":") {
			if failure == nil {
				failure = invalid("The topic " + string(pattern) + " got an empty or invalid " + name + ".")
			}
			return match
		}
		return wireID(value)
	})
	if failure != nil {
		return "", failure
	}
	return topic, nil
}

// wireID answers an id as the hubs write it in a topic: a GUID as 32 lowercase hex digits; anything else as given.
func wireID(value string) string {
	if guidPattern.MatchString(value) {
		return strings.ToLower(strings.ReplaceAll(value, "-", ""))
	}
	return value
}

func containsString(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}
