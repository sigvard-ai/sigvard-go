package sigvard

import (
	"regexp"
	"sort"
	"strings"
	"sync"
)

// topicMatcher tells whether a wire topic received on a hub belongs to a catalogue pattern.
type topicMatcher struct {
	pattern TopicPattern
	hub     LiveHub
	regex   *regexp.Regexp
}

var (
	topicMatchersOnce sync.Once
	topicMatchers     []topicMatcher
)

// patternOf answers the catalogue pattern a wire topic received on hub belongs to; false for a topic the catalogue
// lacks.
func patternOf(topic string, hub LiveHub) (TopicPattern, bool) {
	topicMatchersOnce.Do(func() {
		for _, pattern := range LiveTopicPatterns() {
			bare, _, _ := strings.Cut(string(pattern), "#")
			pieces := topicPlaceholder.Split(bare, -1)
			for i, piece := range pieces {
				pieces[i] = regexp.QuoteMeta(piece)
			}
			topicMatchers = append(topicMatchers, topicMatcher{pattern: pattern, hub: liveTopics[pattern].Hub,
				regex: regexp.MustCompile("^" + strings.Join(pieces, "[^:]+") + "$")})
		}
		// A pattern with fewer placeholders is the more particular one: it is tried first.
		sort.SliceStable(topicMatchers, func(i, j int) bool {
			return strings.Count(string(topicMatchers[i].pattern), "{") < strings.Count(string(topicMatchers[j].pattern), "{")
		})
	})
	for _, matcher := range topicMatchers {
		if matcher.hub == hub && matcher.regex.MatchString(topic) {
			return matcher.pattern, true
		}
	}
	return "", false
}
