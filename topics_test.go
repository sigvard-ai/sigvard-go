package sigvard

import (
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestWritesIdsAsTheHubsWriteThemAndFillsTheOrganization(t *testing.T) {
	cases := []struct {
		pattern TopicPattern
		ids     []string
		want    string
	}{
		{TopicRunStatus.Pattern, []string{"3F2A0000-1111-2222-3333-444455556666"}, "run:3f2a0000111122223333444455556666:status"},
		{TopicRunExports.Pattern, []string{"r1", "s2"}, "run:r1:exports:s2"},
		{TopicOrgNoticesBilling.Pattern, nil, "org:org1:notices"},
		{TopicOrgTopUp.Pattern, []string{"t9"}, "org:org1:top-up:t9"},
		{TopicOrgTopUp.Pattern, []string{"org2", "t9"}, "org:org2:top-up:t9"},
		{TopicRequirements.Pattern, []string{"d", "m", "abc"}, "requirements:org1:d:m:abc"},
		{TopicPlatformStatus.Pattern, nil, "platform:status"},
	}
	for _, c := range cases {
		got, err := topicFor(c.pattern, c.ids, "org1")
		if err != nil || got != c.want {
			t.Errorf("%s %v: got %q %v", c.pattern, c.ids, got, err)
		}
	}
	var invalidErr *InvalidRequestError
	for _, ids := range [][]string{nil, {"a", "b"}, {"a:b"}, {""}} {
		if _, err := topicFor(TopicRunStatus.Pattern, ids, "org1"); !errors.As(err, &invalidErr) {
			t.Errorf("%v: got %v", ids, err)
		}
	}
	if _, err := topicFor(TopicOrgSweeps.Pattern, nil, ""); !errors.As(err, &invalidErr) {
		t.Errorf("no organization: got %v", err)
	}
	if wireID("not-a-guid") != "not-a-guid" || wireID("3f2a0000111122223333444455556666") != "3f2a0000111122223333444455556666" {
		t.Error("wireID changed an id it should keep")
	}
}

func TestFindsThePatternOfAWireTopicOnItsHub(t *testing.T) {
	cases := []struct {
		topic string
		hub   LiveHub
		want  TopicPattern
	}{
		{"run:abc:status", HubRuns, TopicRunStatus.Pattern},
		{"run:abc:exports:s1", HubRuns, TopicRunExports.Pattern},
		{"org:o1:notices", HubRuns, TopicOrgNotices.Pattern},
		{"org:o1:notices", HubBilling, TopicOrgNoticesBilling.Pattern},
		{"org:o1:events", HubInference, TopicOrgEventsInference.Pattern},
		{"platform:status", HubOrganization, TopicPlatformStatus.Pattern},
	}
	for _, c := range cases {
		if got, ok := patternOf(c.topic, c.hub); !ok || got != c.want {
			t.Errorf("%s on %s: got %q %v", c.topic, c.hub, got, ok)
		}
	}
	if _, ok := patternOf("run:abc:status", HubDatasets); ok {
		t.Error("a runs topic matched on the datasets hub")
	}
	if _, ok := patternOf("run:abc:nothing", HubRuns); ok {
		t.Error("an unknown topic matched")
	}
}

func TestDerivesTheHubAddressesFromTheBaseURLUnlessGiven(t *testing.T) {
	if got := hubURL("https://tuning.sigvard.ai/api/", HubRuns, nil); got != "https://tuning.sigvard.ai/app/runs/hub" {
		t.Error(got)
	}
	if got := hubURL("https://tuning.sigvard.ai/api", HubOrganization, nil); got != "https://tuning.sigvard.ai/api/organization/hub" {
		t.Error(got)
	}
	if got := hubURL("https://tuning.sigvard.ai/api", HubRuns, map[string]string{"runs": "http://localhost:7142/app/runs/hub/"}); got != "http://localhost:7142/app/runs/hub" {
		t.Error(got)
	}
	for hub := range hubPaths {
		if hubURL("https://x/api", hub, nil) == "https://x" {
			t.Errorf("%s has no path", hub)
		}
	}
}

func TestTheCatalogueIsTypedAndCopiedOut(t *testing.T) {
	topics := LiveTopics()
	if len(topics) != 60 || len(LiveTopicPatterns()) != 60 {
		t.Fatalf("%d topics", len(topics))
	}
	if topics[TopicRunStatus.Pattern].Payload != reflect.TypeFor[RunStatusFrame]() ||
		topics[TopicRunHubPushes.Pattern].Payload != reflect.TypeFor[[]HubPushView]() ||
		topics[TopicRunVRAM.Pattern].Payload != reflect.TypeFor[json.RawMessage]() {
		t.Error("payload types")
	}
	topics[TopicRunStatus.Pattern].Scopes[0] = "changed"
	if LiveTopics()[TopicRunStatus.Pattern].Scopes[0] != "runs:read" {
		t.Error("LiveTopics answered the catalogue itself")
	}
	for pattern, entry := range topics {
		if entry.Pattern != pattern || hubPaths[entry.Hub] == "" || entry.Payload == nil {
			t.Errorf("%s: %+v", pattern, entry)
		}
		if entry.Read != "" {
			if _, ok := operationTable[entry.Read]; !ok {
				t.Errorf("%s reads %s, which is not a published operation", pattern, entry.Read)
			}
		}
	}
}

// TestTheCatalogueMatchesTheTypeScriptSDKs holds the Go catalogue to the TypeScript SDK's (src/Sdk/typescript), which
// its own test holds to the guide: the same patterns, hubs, scopes, reads and flags. Skipped outside the repository.
func TestTheCatalogueMatchesTheTypeScriptSDKs(t *testing.T) {
	source, err := os.ReadFile("../typescript/src/live/topics.ts")
	if err != nil {
		t.Skip("the TypeScript SDK is not beside this module")
	}
	constants := map[string][]string{"RUNS": {"runs:read"}, "DATASETS": {"datasets:read"}, "BILLING": {"billing:read"}, "INFERENCE": {"inference:read"}}
	line := regexp.MustCompile(`(?m)^\s*'([^']+)': \{ hub: '(\w+)', scopes: (\[[^\]]*\]|[A-Z]+)(.*)\},\r?$`)
	quoted := regexp.MustCompile(`'([^']+)'`)
	read := regexp.MustCompile(`read: '(\w+)'`)
	matches := line.FindAllStringSubmatch(string(source), -1)
	if len(matches) != len(liveTopics) {
		t.Fatalf("TypeScript has %d topics, Go %d", len(matches), len(liveTopics))
	}
	for _, match := range matches {
		pattern, hub, scopesText, rest := TopicPattern(match[1]), LiveHub(match[2]), match[3], match[4]
		entry, ok := liveTopics[pattern]
		if !ok {
			t.Errorf("%s is missing", pattern)
			continue
		}
		scopes, ok := constants[scopesText]
		if !ok {
			scopes = []string{}
			for _, scope := range quoted.FindAllStringSubmatch(scopesText, -1) {
				scopes = append(scopes, scope[1])
			}
		}
		wantRead := ""
		if found := read.FindStringSubmatch(rest); found != nil {
			wantRead = found[1]
		}
		if entry.Hub != hub || !slices.Equal(entry.Scopes, scopes) || entry.Read != wantRead ||
			entry.Stream != strings.Contains(rest, "stream: true") ||
			entry.OrganizationFeed != strings.Contains(rest, "organizationFeed: true") {
			t.Errorf("%s differs: %+v", pattern, entry)
		}
	}
}
