package notifications

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestCategorySelectionPersistsAndLegacyStateDefaultsToAll(t *testing.T) {
	s := fixture(t)
	config := Config{Enabled: true, Format: "json", URL: "https://receiver.invalid/fixture"}
	if err := s.Configure(config, false); err != nil {
		t.Fatal(err)
	}
	if len(s.View().Categories) != len(actions) || len(s.View().CategoryOptions) != len(actions) {
		t.Fatal(s.View())
	}
	for _, option := range CategoryOptions() {
		if _, ok := actions[option.ID]; !ok || option.Name == "" {
			t.Fatal(option)
		}
	}
	// A fixture written before categories existed still opts into all categories.
	raw, _ := os.ReadFile(s.file)
	var legacy map[string]json.RawMessage
	json.Unmarshal(raw, &legacy)
	var cfg map[string]json.RawMessage
	json.Unmarshal(legacy["config"], &cfg)
	delete(cfg, "categories")
	delete(cfg, "discord_mode")
	legacy["config"], _ = json.Marshal(cfg)
	raw, _ = json.Marshal(legacy)
	os.WriteFile(s.file, raw, 0600)
	reopened, err := Open(filepath.Dir(filepath.Dir(s.file)), false)
	if err != nil || len(reopened.View().Categories) != len(actions) || reopened.View().DiscordMode != DiscordResults {
		t.Fatal(err)
	}
	for _, selection := range [][]string{{"image", "project"}, {}} {
		config.Categories = selection
		if err = s.Configure(config, false); err != nil {
			t.Fatal(err)
		}
		reopened, err = Open(filepath.Dir(filepath.Dir(s.file)), false)
		if err != nil {
			t.Fatal(err)
		}
		want := []string{}
		if len(selection) > 0 {
			want = []string{"project", "image"}
		}
		if !reflect.DeepEqual(reopened.View().Categories, want) {
			t.Fatal(reopened.View().Categories, want)
		}
	}
	for _, selection := range [][]string{{"invalid"}, {"project", "project"}} {
		config.Categories = selection
		if err = s.Configure(config, false); err == nil {
			t.Fatal("Invalid category selection accepted")
		}
	}
	config.Categories = []string{"project"}
	s.Configure(config, false)
	config.Categories[0] = "image"
	view := s.View()
	view.Categories[0] = "image"
	if s.View().Categories[0] != "project" {
		t.Fatal("Caller mutated saved preferences")
	}
}
func TestDiscordResultsOnlyFiltersStartsFromLocalAndRemote(t *testing.T) {
	s := fixture(t)
	config := Config{Enabled: true, Format: "discord", URL: "https://discord.com/api/webhooks/123/fixture"}
	if err := s.Configure(config, false); err != nil {
		t.Fatal(err)
	}
	s.Emit(New("project", "apply", "started", "", "local project"))
	remoteStart := New("project", "apply", "started", "", "remote project")
	remoteResult := New("project", "apply", "partial", "", "remote project")
	if err := s.Accept("remote", "Remote", []Event{remoteStart, remoteResult}); err != nil {
		t.Fatal(err)
	}
	s.Emit(New("project", "apply", "completed", "", "local project"))
	s.Emit(New("monitor", "unhealthy", "failed", "", "container"))
	s.Emit(New("monitor", "unhealthy", "completed", "", "container"))
	s.Emit(New("project", "apply", "unknown", "", "local project"))
	s.Emit(New("webhook", "test", "completed", "", "test"))
	var statuses []string
	for _, event := range s.Batch() {
		statuses = append(statuses, event.Status)
	}
	if want := []string{"partial", "completed", "failed", "completed", "unknown", "completed"}; !reflect.DeepEqual(statuses, want) || s.View().Dropped != 0 {
		t.Fatal(statuses, s.View())
	}

	config.DiscordMode = DiscordAll
	if err := s.Configure(config, false); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(filepath.Dir(filepath.Dir(s.file)), false)
	if err != nil {
		t.Fatal(err)
	}
	config.DiscordMode = ""
	if err := reopened.Configure(config, false); err != nil || reopened.View().DiscordMode != DiscordAll {
		t.Fatal(err, reopened.View())
	}
	if err := reopened.Accept("remote", "Remote", []Event{remoteStart}); err != nil || reopened.View().Pending != 0 {
		t.Fatal("Filtered start was replayed", err, reopened.View())
	}
	reopened.Emit(New("project", "apply", "started", "", "local project"))
	if reopened.View().Pending != 1 {
		t.Fatal("All events discarded a new start", reopened.View())
	}
	config = Config{Enabled: true, Format: "json", URL: "https://receiver.invalid", DiscordMode: DiscordResults}
	if err := reopened.Configure(config, false); err != nil {
		t.Fatal(err)
	}
	reopened.Emit(New("project", "apply", "started", "", "local project"))
	if reopened.View().Pending != 1 {
		t.Fatal("Discord mode affected JSON delivery", reopened.View())
	}
}
func TestCategoriesFilterLocalAndRemoteWithoutDroppingOutboxOrTestEvents(t *testing.T) {
	s := fixture(t)
	s.Configure(Config{Enabled: true, Format: "json", URL: "https://receiver.invalid", Categories: []string{"project"}}, false)
	s.Emit(New("image", "pull", "completed", "", "image"))
	s.Emit(New("project", "start", "completed", "", "project"))
	if s.View().Pending != 1 || s.View().Dropped != 0 {
		t.Fatal(s.View())
	}
	remote := New("image", "pull", "completed", "", "remote image")
	if err := s.Accept("remote", "Remote", []Event{remote, remote}); err != nil || s.View().Pending != 1 {
		t.Fatal(err, s.View())
	}
	if len(s.data.Seen) != 1 {
		t.Fatal("Filtered remote event not durably acknowledged/deduplicated")
	}
	relay, err := Open(t.TempDir(), true)
	if err != nil {
		t.Fatal(err)
	}
	relay.Emit(remote)
	if len(relay.Batch()) != 1 {
		t.Fatal("Agent filtered central history metadata")
	}
	if err = relay.Ack([]string{remote.ID}); err != nil || len(relay.Batch()) != 0 {
		t.Fatal(err)
	}
	s.Configure(Config{Enabled: true, Format: "json", URL: "https://receiver.invalid", Categories: []string{}}, false)
	s.Emit(New("project", "restart", "completed", "", "project"))
	s.Emit(New("webhook", "configure", "completed", "", "settings"))
	s.Emit(New("webhook", "test", "completed", "", "test"))
	if s.View().Pending != 1 || s.Batch()[0].Action != "test" {
		t.Fatal(s.Batch())
	}
	// A replay of an excluded event must not appear when its category is enabled later.
	s.Configure(Config{Enabled: true, Format: "json", URL: "https://receiver.invalid", Categories: []string{"image"}}, false)
	if err = s.Accept("remote", "Remote", []Event{remote}); err != nil || s.View().Pending != 0 {
		t.Fatal(err, s.View())
	}
}
func TestExcludedCategoriesDoNotConsumeQueueCapacityOrCountAsFailures(t *testing.T) {
	s := fixture(t)
	s.Configure(Config{Enabled: true, Format: "json", URL: "https://receiver.invalid", Categories: []string{}}, false)
	for i := 0; i < MaxPending+1; i++ {
		s.Emit(New("image", "pull", "completed", "", "image"))
	}
	if s.View().Pending != 0 || s.View().Dropped != 0 {
		t.Fatal(s.View())
	}
	for i := 0; i < MaxPending; i++ {
		s.data.Pending = append(s.data.Pending, pending{Event: New("webhook", "test", "completed", "", "fixture")})
	}
	if err := s.Accept("remote", "Remote", []Event{New("image", "pull", "completed", "", "filtered")}); err != nil {
		t.Fatal("Filtered event rejected by a full queue", err)
	}
	// Defensive delivery policy for an excluded event already present in persisted state.
	s.data.Pending = []pending{{Event: New("image", "pull", "completed", "", "filtered"), Next: time.Now()}}
	if !s.SendOne(context.Background(), &http.Client{}) || s.View().Pending != 0 || s.View().Dropped != 0 {
		t.Fatal(s.View())
	}
}
