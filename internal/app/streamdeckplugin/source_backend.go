package streamdeckplugin

import (
	"fmt"
	"time"

	hwsensorsservice "github.com/moeilijk/hwinfo-streamdeck/pkg/service"
)

// sourceBackend is the product-specific side of the sensor sources: what a
// source is and how its data is fetched. The core never talks to a bridge or
// an endpoint directly.
type sourceBackend interface {
	// Start brings the backend up and keeps it up until Stop: it watches what
	// it started and restarts it when it stops or never came up. Start is
	// idempotent. The core calls it when the global settings are known, and
	// again when they change; Stop at plugin exit.
	Start() error
	Stop()

	// Sources lists every source with its current state. A source that does
	// not answer within timeout is listed as not available.
	// An error means no source is available at all (for example the backend
	// is not up yet). Without an error the list holds at least the primary
	// source; an empty list without an error is a bug in the backend.
	Sources(timeout time.Duration) ([]hwsensorsservice.Source, error)

	// Sensors lists the sensors of all sources, with source-qualified UIDs.
	// Sources that do not answer within timeout are left out; one dead source
	// never delays the others.
	Sensors(timeout time.Duration) ([]hwsensorsservice.Sensor, error)

	// Readings returns the readings of one sensor, by its full UID, or an
	// error when its source does not answer within timeout.
	Readings(uid string, timeout time.Duration) ([]hwsensorsservice.Reading, error)

	// Restart restarts what serves one source ("" is the primary source).
	// A backend that serves several sources from one process restarts them
	// all.
	Restart(sourceID string)
}

// sourceCallTimeout bounds every call the core makes into the backend.
const sourceCallTimeout = 2 * time.Second

// sourceStaleFloor is the shortest time a source's poll time may stand still
// before its values count as gone.
const sourceStaleFloor = 5 * time.Second

// sourceCache is the core's one cache of the source list, kept for
// pollTimeCacheTTL. It is accessed under Plugin.mu.
type sourceCache struct {
	sources []hwsensorsservice.Source
	err     error
	at      time.Time
}

// cachedSources returns the backend's source list, cached for
// pollTimeCacheTTL so every tile in one tick judges the same state. A failed
// call is cached too, as "no source available".
func (p *Plugin) cachedSources() ([]hwsensorsservice.Source, error) {
	p.mu.RLock()
	ttl := p.sourceCacheTTL()
	if c := p.sourceCache; !c.at.IsZero() && time.Since(c.at) < ttl {
		p.mu.RUnlock()
		return c.sources, c.err
	}
	p.mu.RUnlock()

	sources, err := p.backend.Sources(sourceCallTimeout)
	if err == nil && len(sources) == 0 {
		err = fmt.Errorf("backend listed no source")
	}

	p.mu.Lock()
	p.sourceCache = sourceCache{sources: sources, err: err, at: time.Now()}
	p.mu.Unlock()
	return sources, err
}

// sourceCacheTTL is the cache lifetime. Caller holds p.mu.
func (p *Plugin) sourceCacheTTL() time.Duration {
	if p.pollTimeCacheTTL == 0 {
		return defaultPollInterval
	}
	return p.pollTimeCacheTTL
}

// invalidateSourceCache makes the next call ask the backend again.
func (p *Plugin) invalidateSourceCache() {
	p.mu.Lock()
	p.sourceCache = sourceCache{}
	p.mu.Unlock()
}

// staleAfter is how long the poll time of src may stand still before its
// values count as gone: three of its own polling periods, at least
// sourceStaleFloor, plus the cache lifetime, because a cached poll time can
// already be that old when it is judged.
func (p *Plugin) staleAfter(src hwsensorsservice.Source) time.Duration {
	bound := 3 * src.PollPeriod()
	if bound < sourceStaleFloor {
		bound = sourceStaleFloor
	}
	p.mu.RLock()
	ttl := p.sourceCacheTTL()
	p.mu.RUnlock()
	return bound + ttl
}

// pollTimeFresh reports whether a poll time is set and no older than
// staleAfter.
func pollTimeFresh(pollTime uint64, staleAfter time.Duration) bool {
	return pollTime != 0 && time.Since(time.Unix(0, int64(pollTime))) <= staleAfter
}

// sourcePollForUID returns the poll time of the source behind a sensor UID
// and how long it may stand still. A missing source, or a source other than
// the primary one that reports itself unavailable, is an error, so callers
// fall through to their unavailable handling. The primary source is judged
// on its poll time alone.
func (p *Plugin) sourcePollForUID(uid string) (uint64, time.Duration, error) {
	sourceID, _ := hwsensorsservice.SplitSensorUID(uid)
	sources, err := p.cachedSources()
	if err != nil {
		return 0, 0, err
	}
	for _, s := range sources {
		if s.ID() != sourceID {
			continue
		}
		if sourceID != hwsensorsservice.LocalSourceID && !s.Available() {
			return 0, 0, fmt.Errorf("source %s unavailable", sourceID)
		}
		return s.PollTime(), p.staleAfter(s), nil
	}
	return 0, 0, fmt.Errorf("source %s not present", sourceID)
}

// pollTimeForUID returns the poll time that gates rendering for a sensor
// UID: the primary source's for plain UIDs, the owning source's for
// source-qualified UIDs.
func (p *Plugin) pollTimeForUID(uid string) (uint64, error) {
	pollTime, _, err := p.sourcePollForUID(uid)
	return pollTime, err
}

// primaryPollTime is the poll time of the primary source, for the status in
// the Settings inspector.
func (p *Plugin) primaryPollTime() (uint64, error) {
	return p.pollTimeForUID("")
}

// freshPollTimeForUID returns the poll time of the source behind a sensor
// UID and whether that source is present and still polling.
func (p *Plugin) freshPollTimeForUID(uid string) (uint64, bool) {
	pollTime, staleAfter, err := p.sourcePollForUID(uid)
	if err != nil || !pollTimeFresh(pollTime, staleAfter) {
		return 0, false
	}
	return pollTime, true
}

// sensors lists the sensors of all sources.
func (p *Plugin) sensors() ([]hwsensorsservice.Sensor, error) {
	return p.backend.Sensors(sourceCallTimeout)
}

// readings returns the readings of one sensor, by its full UID.
func (p *Plugin) readings(uid string) ([]hwsensorsservice.Reading, error) {
	return p.backend.Readings(uid, sourceCallTimeout)
}

// getReading returns one reading of a sensor, with all readings of that
// sensor.
func (p *Plugin) getReading(suid string, rid int32) (hwsensorsservice.Reading, []hwsensorsservice.Reading, error) {
	rbs, err := p.readings(suid)
	if err != nil {
		return nil, nil, fmt.Errorf("getReading ReadingsBySensor failed: %v", err)
	}
	for _, r := range rbs {
		if r.ID() == rid {
			return r, rbs, nil
		}
	}
	return nil, rbs, fmt.Errorf("ReadingID does not exist: %s", suid)
}

// restartSourcesOf asks the backend to restart what serves the sources of
// a tile's sensor UIDs, each source once. A tile without a configured sensor
// restarts the primary source.
func (p *Plugin) restartSourcesOf(uids ...string) {
	seen := make(map[string]bool)
	for _, uid := range uids {
		if uid == "" {
			continue
		}
		sourceID, _ := hwsensorsservice.SplitSensorUID(uid)
		if !seen[sourceID] {
			seen[sourceID] = true
			p.backend.Restart(sourceID)
		}
	}
	if len(seen) == 0 {
		p.backend.Restart(hwsensorsservice.LocalSourceID)
	}
}

// sourcesPayload lists the sensor sources for the Property Inspectors'
// source filter; nil (filter hidden) when no source is available.
func (p *Plugin) sourcesPayload() []evSendCatalogSource {
	sources, err := p.cachedSources()
	if err != nil {
		return nil
	}
	out := make([]evSendCatalogSource, 0, len(sources))
	for _, src := range sources {
		out = append(out, evSendCatalogSource{ID: src.ID(), Name: src.Name()})
	}
	return out
}

// withTimeout runs call and gives up after timeout.
func withTimeout[T any](timeout time.Duration, what string, call func() (T, error)) (T, error) {
	type result struct {
		v   T
		err error
	}
	ch := make(chan result, 1)
	go func() {
		v, err := call()
		ch <- result{v, err}
	}()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case res := <-ch:
		return res.v, res.err
	case <-timer.C:
		var zero T
		return zero, fmt.Errorf("%s timeout", what)
	}
}
