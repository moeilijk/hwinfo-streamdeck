package hwinfostreamdeckplugin

import (
	"fmt"
	"log"
	"sort"
	"strings"

	hwsensorsservice "github.com/moeilijk/hwinfo-streamdeck/pkg/service"
)

func sensorCategory(sensorID, sensorName string) string {
	value := strings.ToLower(sensorID + " " + sensorName)

	switch {
	case strings.Contains(value, "/amdcpu"),
		strings.Contains(value, "/intelcpu"),
		strings.Contains(value, "/cpu"),
		strings.Contains(value, "ryzen"),
		strings.Contains(value, "threadripper"),
		strings.Contains(value, "core i"),
		strings.Contains(value, "xeon"):
		return "cpu"
	case strings.Contains(value, "/gpu"),
		strings.Contains(value, "nvidia"),
		strings.Contains(value, "geforce"),
		strings.Contains(value, "radeon"),
		strings.Contains(value, "rtx"),
		strings.Contains(value, "gtx"),
		strings.Contains(value, "arc"),
		strings.Contains(value, "gpu"):
		return "gpu"
	case strings.Contains(value, "/ram"),
		strings.Contains(value, "/memory"),
		strings.Contains(value, "memory"),
		strings.Contains(value, "ram"):
		return "memory"
	case strings.Contains(value, "/hdd"),
		strings.Contains(value, "/ssd"),
		strings.Contains(value, "/nvme"),
		strings.Contains(value, "/storage"),
		strings.Contains(value, "disk"),
		strings.Contains(value, "drive"),
		strings.Contains(value, "ssd"),
		strings.Contains(value, "hdd"),
		strings.Contains(value, "nvme"):
		return "disk"
	case strings.Contains(value, "/nic"),
		strings.Contains(value, "/network"),
		strings.Contains(value, "network"),
		strings.Contains(value, "ethernet"),
		strings.Contains(value, "wireless"),
		strings.Contains(value, "wifi"),
		strings.Contains(value, "wi-fi"),
		strings.Contains(value, "wlan"),
		strings.Contains(value, "lan"):
		return "network"
	case strings.Contains(value, "/lpc"),
		strings.Contains(value, "/mainboard"),
		strings.Contains(value, "motherboard"),
		strings.Contains(value, "mainboard"),
		strings.Contains(value, "chipset"),
		strings.Contains(value, "superio"),
		strings.Contains(value, "nuvoton"),
		strings.Contains(value, "ite"):
		return "motherboard"
	default:
		return "other"
	}
}

func searchText(parts ...string) string {
	filtered := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(strings.ToLower(part))
		if part != "" {
			filtered = append(filtered, part)
		}
	}
	return strings.Join(filtered, " ")
}

func sensorPayload(sensorID, sensorName string) *evSendSensorsPayloadSensor {
	category := sensorCategory(sensorID, sensorName)
	source, _ := hwsensorsservice.SplitSensorUID(sensorID)
	return &evSendSensorsPayloadSensor{
		UID:        sensorID,
		Name:       sensorName,
		Category:   category,
		SearchText: searchText(sensorName, category, sensorID, hwsensorsservice.SourceDisplayName(source)),
		Source:     source,
	}
}

func readingPayload(sensorID, sensorName string, reading hwsensorsservice.Reading) *evSendReadingsPayloadReading {
	category := sensorCategory(sensorID, sensorName)
	source, _ := hwsensorsservice.SplitSensorUID(sensorID)
	return &evSendReadingsPayloadReading{
		ID:         reading.ID(),
		Label:      reading.Label(),
		Prefix:     reading.Unit(),
		Unit:       reading.Unit(),
		Type:       reading.Type(),
		SensorUID:  sensorID,
		SensorName: sensorName,
		Category:   category,
		SearchText: searchText(sensorName, category, reading.Type(), reading.Label(), reading.Unit(), hwsensorsservice.SourceDisplayName(source)),
		Source:     source,
	}
}

func (p *Plugin) favoriteReadingsSnapshot() []favoriteReading {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if len(p.globalSettings.FavoriteReadings) == 0 {
		return nil
	}

	out := make([]favoriteReading, len(p.globalSettings.FavoriteReadings))
	copy(out, p.globalSettings.FavoriteReadings)
	return out
}

// sendCatalogToPropertyInspector sends the catalog with the readings of the
// source of the tile's sensor.
func (p *Plugin) sendCatalogToPropertyInspector(action, context string, settings *actionSettings, sensors []hwsensorsservice.Sensor) error {
	source, _ := hwsensorsservice.SplitSensorUID(settings.SensorUID)
	return p.sendCatalogForSource(action, context, settings, sensors, source)
}

// sendCatalogForSource sends the sensors of all sources, so the inspector
// can list them per source, and the readings of one source only: with many
// sources the readings of all of them make every inspector slow to open.
// The inspector asks for another source's readings when its Source filter
// changes (requestCatalogSource).
func (p *Plugin) sendCatalogForSource(action, context string, settings *actionSettings, sensors []hwsensorsservice.Sensor, source string) error {
	payload := evSendCatalogPayload{Catalog: p.buildCatalog(sensors, source), Settings: settings}
	return p.sd.SendToPropertyInspector(action, context, payload)
}

// buildCatalog lists every sensor and the readings of the sensors of source.
func (p *Plugin) buildCatalog(sensors []hwsensorsservice.Sensor, source string) *evSendCatalogPayloadCatalog {
	catalog := &evSendCatalogPayloadCatalog{
		Source:    source,
		Sensors:   make([]*evSendSensorsPayloadSensor, 0, len(sensors)),
		Readings:  make([]*evSendReadingsPayloadReading, 0),
		Favorites: p.favoriteReadingsSnapshot(),
	}

	catalog.Sources = p.sourcesPayload()

	for _, sensor := range sensors {
		sensorID := sensor.ID()
		sensorName := sensor.Name()
		catalog.Sensors = append(catalog.Sensors, sensorPayload(sensorID, sensorName))
		if sensorSource, _ := hwsensorsservice.SplitSensorUID(sensorID); sensorSource != source {
			continue
		}

		readings, err := p.readings(sensorID)
		if err != nil {
			log.Printf("sendCatalogToPropertyInspector ReadingsForSensorID sensor=%s: %v\n", sensorID, err)
			continue
		}

		for _, reading := range readings {
			catalog.Readings = append(catalog.Readings, readingPayload(sensorID, sensorName, reading))
		}
	}

	return catalog
}

func favoriteID(sensorUID string, readingID int32) string {
	return fmt.Sprintf("%s|%d", sensorUID, readingID)
}

func findSensorName(sensors []hwsensorsservice.Sensor, sensorID string) string {
	for _, sensor := range sensors {
		if sensor.ID() == sensorID {
			return sensor.Name()
		}
	}
	return sensorID
}

func favoriteFromSelection(sensorName string, settings *actionSettings, reading hwsensorsservice.Reading) favoriteReading {
	category := sensorCategory(settings.SensorUID, sensorName)
	return favoriteReading{
		ID:           favoriteID(settings.SensorUID, settings.ReadingID),
		SensorUID:    settings.SensorUID,
		SensorName:   sensorName,
		ReadingID:    settings.ReadingID,
		ReadingLabel: reading.Label(),
		ReadingUnit:  reading.Unit(),
		Category:     category,
	}
}

func findFavoriteByID(favorites []favoriteReading, id string) (favoriteReading, int, bool) {
	for i, favorite := range favorites {
		if favorite.ID == id {
			return favorite, i, true
		}
	}
	return favoriteReading{}, -1, false
}

func sortFavorites(favorites []favoriteReading) {
	sort.SliceStable(favorites, func(i, j int) bool {
		left := favorites[i]
		right := favorites[j]

		if left.Category != right.Category {
			return left.Category < right.Category
		}
		if left.SensorName != right.SensorName {
			return left.SensorName < right.SensorName
		}
		if left.ReadingLabel != right.ReadingLabel {
			return left.ReadingLabel < right.ReadingLabel
		}
		return left.ID < right.ID
	})
}

func (p *Plugin) persistGlobalSettings() error {
	p.mu.RLock()
	gs := p.globalSettings
	p.mu.RUnlock()
	return p.sd.SetGlobalSettings(gs)
}

func (p *Plugin) toggleFavoriteSelection(action, context string, settings *actionSettings) error {
	if settings == nil || settings.SensorUID == "" || settings.ReadingID == 0 || !settings.IsValid {
		return fmt.Errorf("favorite requires a valid sensor and reading selection")
	}

	sensors, err := p.sensors()
	if err != nil {
		return err
	}

	reading, _, err := p.getReading(settings.SensorUID, settings.ReadingID)
	if err != nil {
		return err
	}

	favorite := favoriteFromSelection(findSensorName(sensors, settings.SensorUID), settings, reading)

	p.mu.Lock()
	_, index, exists := findFavoriteByID(p.globalSettings.FavoriteReadings, favorite.ID)
	if exists {
		p.globalSettings.FavoriteReadings = append(
			p.globalSettings.FavoriteReadings[:index],
			p.globalSettings.FavoriteReadings[index+1:]...,
		)
	} else {
		p.globalSettings.FavoriteReadings = append(p.globalSettings.FavoriteReadings, favorite)
		sortFavorites(p.globalSettings.FavoriteReadings)
	}
	p.mu.Unlock()

	if err := p.persistGlobalSettings(); err != nil {
		return err
	}

	return p.sendCatalogToPropertyInspector(action, context, settings, sensors)
}

func (p *Plugin) removeFavorite(action, context string, settings *actionSettings, favoriteID string) error {
	if favoriteID == "" {
		return fmt.Errorf("favorite id is required")
	}

	p.mu.Lock()
	_, index, exists := findFavoriteByID(p.globalSettings.FavoriteReadings, favoriteID)
	if !exists {
		p.mu.Unlock()
		return nil
	}
	p.globalSettings.FavoriteReadings = append(
		p.globalSettings.FavoriteReadings[:index],
		p.globalSettings.FavoriteReadings[index+1:]...,
	)
	p.mu.Unlock()

	if err := p.persistGlobalSettings(); err != nil {
		return err
	}

	sensors, err := p.sensors()
	if err != nil {
		return err
	}

	return p.sendCatalogToPropertyInspector(action, context, settings, sensors)
}

// sendCatalogOfSource answers the inspector's request for the readings of
// one source.
func (p *Plugin) sendCatalogOfSource(action, context, source string) {
	sensors, err := p.sensors()
	if err != nil {
		log.Printf("requestCatalogSource sensors: %v", err)
		return
	}
	settings := actionSettings{}
	if action != dialAction {
		if s, err := p.am.getSettings(context); err == nil {
			settings = s
		}
	}
	if err := p.sendCatalogForSource(action, context, &settings, sensors, source); err != nil {
		log.Printf("requestCatalogSource: %v", err)
	}
}
