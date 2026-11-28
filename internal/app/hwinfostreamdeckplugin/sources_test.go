package hwinfostreamdeckplugin

import (
	"fmt"
	"sync"
	"testing"
	"time"

	hwsensorsservice "github.com/moeilijk/hwinfo-streamdeck/pkg/service"
)

func pluginWithSources(sources []hwsensorsservice.Source) *Plugin {
	return &Plugin{
		backend: &bridgeBackend{hw: stubHardwareService{sources: sources}},
	}
}

func TestPollTimeForUIDRoutesBySource(t *testing.T) {
	now := uint64(time.Now().UnixNano())
	p := pluginWithSources([]hwsensorsservice.Source{
		stubSource{id: "", pollTime: 1, available: true},
		stubSource{id: "remote0", pollTime: now, available: true},
		stubSource{id: "remote1", pollTime: now, available: false},
	})

	// Plain (local) uid: the local poll time via the existing path.
	if pt, err := p.pollTimeForUID("12345600"); err != nil || pt != 1 {
		t.Errorf("local uid: pollTime = %d, err = %v; want 1, nil", pt, err)
	}
	// Source-qualified uid: that source's poll time.
	if pt, err := p.pollTimeForUID("remote0::12345600"); err != nil || pt != now {
		t.Errorf("remote0 uid: pollTime = %d, err = %v; want %d, nil", pt, err, now)
	}
	// Unavailable source: error, so tiles fall into their unavailable path.
	if _, err := p.pollTimeForUID("remote1::12345600"); err == nil {
		t.Error("remote1 (unavailable) uid: want error, got nil")
	}
	// Vanished source: error.
	if _, err := p.pollTimeForUID("remote9::12345600"); err == nil {
		t.Error("remote9 (absent) uid: want error, got nil")
	}
}

func TestFreshPollTimeForUID(t *testing.T) {
	now := uint64(time.Now().UnixNano())
	stale := uint64(time.Now().Add(-time.Minute).UnixNano())
	p := pluginWithSources([]hwsensorsservice.Source{
		stubSource{id: "remote0", pollTime: now, available: true},
		stubSource{id: "remote1", pollTime: stale, available: true},
	})

	// stubHardwareService reports local poll time 1: a local source that
	// stopped polling is not fresh either.
	if _, fresh := p.freshPollTimeForUID("12345600"); fresh {
		t.Error("local uid with a stale poll time must not be fresh")
	}
	if pt, fresh := p.freshPollTimeForUID("remote0::1"); !fresh || pt != now {
		t.Errorf("recently polled remote source: pollTime = %d, fresh = %v; want %d, true", pt, fresh, now)
	}
	// A source that stopped polling (e.g. 12h shared-memory limit) must not
	// keep feeding its last value.
	if _, fresh := p.freshPollTimeForUID("remote1::1"); fresh {
		t.Error("stale remote source must not be fresh")
	}
	if _, fresh := p.freshPollTimeForUID("remote9::1"); fresh {
		t.Error("absent remote source must not be fresh")
	}
}

// periodSource is a source that reports its polling period.
type periodSource struct {
	stubSource
	period time.Duration
}

func (s periodSource) PollPeriod() time.Duration { return s.period }

// A source's values count as gone after three of its own polling periods,
// at least 5 s, plus the cache lifetime (core-sync phase 3, point 5.3).
func TestStaleAfterFollowsThePollPeriod(t *testing.T) {
	p := &Plugin{pollTimeCacheTTL: 500 * time.Millisecond}
	for _, tc := range []struct {
		period time.Duration
		want   time.Duration
	}{
		{0, 5*time.Second + 500*time.Millisecond},                 // period not reported
		{time.Second, 5*time.Second + 500*time.Millisecond},       // 3 s is below the floor
		{2 * time.Second, 6*time.Second + 500*time.Millisecond},   // HWiNFO's default
		{5 * time.Second, 15*time.Second + 500*time.Millisecond},  // slow polling
		{10 * time.Second, 30*time.Second + 500*time.Millisecond}, // very slow polling
	} {
		if got := p.staleAfter(periodSource{period: tc.period}); got != tc.want {
			t.Errorf("period %v: staleAfter = %v, want %v", tc.period, got, tc.want)
		}
	}
}

// A poll time is judged against the bound of its own source: 8 s old is gone
// for a source polling every second, still live for one polling every 5 s.
func TestFreshnessUsesTheSourcesOwnBound(t *testing.T) {
	eightSecondsAgo := uint64(time.Now().Add(-8 * time.Second).UnixNano())
	p := pluginWithSources([]hwsensorsservice.Source{
		periodSource{stubSource: stubSource{id: "", pollTime: eightSecondsAgo, available: true}, period: time.Second},
		periodSource{stubSource: stubSource{id: "remote0", pollTime: eightSecondsAgo, available: true}, period: 5 * time.Second},
	})
	if _, fresh := p.freshPollTimeForUID("/cpu"); fresh {
		t.Error("8 s old poll time of a 1 s source must not be fresh")
	}
	if _, fresh := p.freshPollTimeForUID("remote0::/cpu"); !fresh {
		t.Error("8 s old poll time of a 5 s source must still be fresh")
	}
}

// restartBackend records which sources a tile asks to restart.
type restartBackend struct {
	nopBackend
	mu        sync.Mutex
	restarted []string
}

func (b *restartBackend) Restart(sourceID string) {
	b.mu.Lock()
	b.restarted = append(b.restarted, sourceID)
	b.mu.Unlock()
}

// A tile restarts each source its slots read once, and the primary source
// only when it has no sensor yet.
func TestRestartSourcesOfTheTile(t *testing.T) {
	for _, tc := range []struct {
		uids []string
		want string
	}{
		{nil, `[""]`},
		{[]string{"", ""}, `[""]`},
		{[]string{"/cpu", "/gpu"}, `[""]`},
		{[]string{"remote0::/cpu", "", "remote0::/gpu", "/cpu"}, `["remote0" ""]`},
	} {
		b := &restartBackend{}
		p := &Plugin{backend: b}
		p.restartSourcesOf(tc.uids...)
		if got := fmt.Sprintf("%q", b.restarted); got != tc.want {
			t.Errorf("uids %q: restarted %s, want %s", tc.uids, got, tc.want)
		}
	}
}
