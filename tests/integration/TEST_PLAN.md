# Integration test plan

Each test deletes any leftover slots first, creates new tiles, tests the feature, then removes everything.

---

### test-global-thresholds.js — keys 0–3

**New tiles:** settings (0), reading temp (1), reading load (2), reading suppress (3)
- tiles set to CPU Package / CPU Total / CPU Package

**On:** add global threshold "HighTemp", ReadingType=Temp, operator=>, value=80, enabled=true

**Test (10 assertions):**
1a. Sensor at 45°C → no active threshold on temp tile
1b. Sensor raised to 90°C → global threshold active on temp tile
2.  Load at 90% → no active threshold on load tile (type filter)
3a. Suppress global on suppress tile, sensor at 90°C → suppress tile does not fire
3b. Temp tile (not suppressed) fires during same period
4.  Unsuppress suppress tile → fires again
5a. CPU Package reading received with raw type "Temperature"
5b. Mapped type "Temp" matches global readingType "Temp" — no "None match"
5c. CPU Total maps to "Usage", correctly excluded from Temp global
5d. All reading type strings normalize correctly (Voltage→Volt, Load→Usage, etc.)

**Off:** global threshold deleted, mock reset, all 4 tiles deleted

---

### test-per-tile-thresholds.js — keys 10–13

**New tiles:** settings (10), tile A CPU Package (11), tile B CPU Total (12), tile C CPU Package (13)
- tiles configured to respective readings

**On:** add per-tile threshold on tile A: "HighTemp", operator=>, value=80, dwellMs=1000, cooldownMs=5000

**Test (8 assertions):**
1a. Tile A at 45°C → no active threshold
1b. Tile A at 90°C → per-tile threshold active
2.  Tile B has no active threshold while tile A fires (isolation)
3.  smoothingAlpha=0.3 set on tile C → persisted
4.  updateIntervalOverrideMs=2000 set on tile C → persisted
5a. Override set to 5000ms; sensor at 90°C; at 2.5s mark → tile C not yet evaluated
5b. After 5s total → tile C evaluated and threshold fired
6.  graphHeightPct=60, graphLineThickness=3, textStroke=true, textStrokeColor=#ff0000 on tile C → all persisted

**Off:** updateIntervalOverrideMs reset to 0, mock reset, all 4 tiles deleted

---

### test-composite-thresholds.js — keys 20–21

**New tiles:** settings (20), composite (21)
- mock-bridge active (automatic on the Linux harness)
- Composite slot 0 = CPU Package (temp)

**On:** add threshold on composite slot 0: "SlotHighTemp", operator=>, value=80, dwellMs=1000, cooldownMs=5000

**Test (7 assertions):**
1a. Slot 0 at 45°C → not active
1b. Slot 0 at 90°C → slot 0 threshold active
2a. Slot 0 state confirmed (fires or in cooldown)
2b. Slot 1 configured (CPU Total), no threshold → slot 1 not active while slot 0 fires
3.  smoothingAlpha=0.2 on composite → persisted
4.  updateIntervalOverrideMs=3000 on composite → persisted
5.  slot0 mode Text only and slot1 mode Graph only → persisted

**Off:** mock reset, both tiles deleted

---

### test-derived-thresholds.js — keys 24–26

**New tiles:** settings (24), derived (25), reference reading (26)
- mock-bridge active (automatic on the Linux harness)
- Derived tile: slotCount=2, formula=average, slot 0=CPU Package, slot 1=CPU Core 0
- Reference reading tile: CPU Package

**On:** add global threshold "AllTypesHigh", readingType="" (all types), operator=>, value=80

**Test (7 assertions):**
1a. Sensors at 45°C/42°C (avg ~43.5°C) → derived tile not active
1b. Both sensors raised to 90°C → global threshold active on derived tile
1c. Global threshold also fires on reference reading tile
2a. Suppress global on derived tile; sensors at 90°C → derived tile does not fire
2b. Reference tile still fires while derived is suppressed
3.  Unsuppress derived tile; sensors still at 90°C → derived tile fires again
4.  smoothingAlpha=0.4, updateIntervalOverrideMs=2500, graphHeightPct=70, graphLineThickness=2, textStroke=true on derived tile → all persisted

**Off:** global threshold deleted, mock reset, all 3 tiles deleted

---

### test-composite-global-suppress.js — keys 17–19

**New tiles:** settings (17), composite (18), reference reading (19)
- mock-bridge active (automatic on the Linux harness)
- Composite slot 0 = CPU Package; reference reading tile = CPU Package

**On:** add global threshold "TempHigh", ReadingType=Temp, operator=>, value=80

**Test (5 assertions):**
1a. Sensor at 45°C → composite slot 0 not active
1b. Sensor at 90°C → global threshold active on composite slot 0
2a. Suppress global on composite slot 0; sensor at 90°C → slot 0 does not fire
2b. Reference reading tile (not suppressed) still fires
3.  Unsuppress composite slot 0; sensors still at 90°C → slot 0 fires again

**Off:** sensor reset to 45°C, global threshold deleted, mock reset, all 3 tiles deleted

---

### test-settings-tile.js — key 27

**New tile:** settings (27)
- mock-bridge active (automatic on the Linux harness)

**On:** settings tile connected with mock sensor server running

**Test (5 assertions):**
1a. connectionStatus = Connected
1b. currentRate is a positive number
1c. sourceProfiles is an array
2a. setPollInterval(2000) → currentRate = 2000
2b. pollInterval=2000 persisted to global settings file

**Off:** pollInterval reset to original value, mock reset, settings tile deleted

---

### test-favorites.js — keys 28–30

**New tiles:** settings (28), tile A reading (29), tile B reading (30)
- mock-bridge active (automatic on the Linux harness)
- Tile A configured: sensor /mockcpu/0, reading CPU Package
- Any pre-existing favorites removed

**On:** toggle favorite on tile A (CPU Package)

**Test (6 assertions):**
1a. 1 favorite saved after toggle
1b. Favorite id = /mockcpu/0|<readingId>
1c. Favorite readingLabel = CPU Package
2a. Open tile B → 1 favorite visible in catalog
2b. Apply favorite to tile B → sensorUid = /mockcpu/0
3.  Remove favorite → favorites list empty

**Off:** favorites list empty, mock reset, all 3 tiles deleted

---

### test-source-gone.js — keys 4–7

**New tiles:** settings (4), reading (5), composite (6), derived (7)
- Reading, composite and derived tile set to mock sensors

**Test:**
1.  Each of the three tiles renders an image, and the three images differ
2a. Source gone → reading tile leaves live rendering
2b. Composite tile shows the placeholder of the reading tile
2c. Derived tile shows the placeholder of the reading tile
2d. The open composite inspector is told that the source is gone
3a. Source back → composite tile resumes rendering
3b. Derived tile resumes rendering
3c. The open composite inspector gets its UI back
4a. Source gone again → composite tile shows the placeholder again
4b. Derived tile shows the placeholder again
5.  Each inspector opens on the error, and the error carries the sensors of the tile and the list of sources

**Off:** mock reset, all 4 tiles deleted

---

### test-reading-options.js — keys 14–16

**New tiles:** settings (14), reading tile (15), reading tile for the Range modes on CPU Total (16)

**Test:**
1–4. **Reset on press**, the tests of the product in `product.js`: the inspector is told that the source cannot reset MIN/MAX; resetMinMaxOnPress is off for a new tile; a press keeps the range of the source and the graph history
5.  A new tile has no scaleMode (Manual); Manual 0..100 draws 54 % at that height of the key
6.  scaleMode=auto persisted, the manual limits are kept, Auto draws 54 % on the range of the recent readings
7.  scaleMode=sensor persisted, the source recorded 40..60, 45 % is drawn on that range
8.  Back to Manual → 45 % is drawn on 0..100 again
9.  The tile has no graphStyle (Classic); Classic fills the key with green at 95 % and draws no red
10. graphStyle=soft persisted; Soft leaves a line and a faded fill
11. Soft spectrum draws red at 95 %
12. Back to Classic → the key is filled like Classic again
13. The tile has no unit settings; value and unit are one white line
14. unitDisplay, unitFontSize and unitTextColor persisted; the unit is drawn below the value, in its own size and color
15. unitOffset 6 moves the unit 6 px down, valueOffset -6 moves the value 6 px up, an out-of-range unit size is refused
16. Unit hidden → the value is drawn, the unit is not
17. condensedFont persisted, unitDisplay back to the default
18. textShadow persisted; the backdrop covers the fill
19. **Idle title:** nothing stored on a tile that never set the options; hideWhenZero and a wait of 5 s persisted; the graph above zero and after 2.5 s of zero; faded to the title after the wait; back with a reading above zero; a reading of 0.3 that the tile shows as 0 fades too; switched off → nothing stored
20. **Waiting title:** without the option the placeholder while the source is gone; showTitleWhenUnavailable persisted; with the option the title in place of the placeholder; the graph comes back with the source

**Off:** mock reset, all 3 tiles deleted

---

### test-clock.js — key 17

**New tile:** clock (17)

**Test (7 assertions):**
1.  A new clock key shows weekday, time and date
2.  The colon fades: the image changes within 4 s
3.  A static colon holds the image still
4.  The settings of the inspector are stored on the key
5.  The weekday follows the language (English → Dutch)
6.  12 hour adds AM/PM to the date line
7.  The clock keeps running without a sensor source

**Off:** clock tile deleted

---

### test-global-settings-complete.js — keys 22–23

**New tiles:** settings (22), derived (23)
- The test adds a global threshold of its own, so that "unchanged" is checked on real content

**On:** save a Derived preset

**Test (11 assertions):**
1a. The preset is stored
1b. The settings of the product are unchanged
1c. Favorites unchanged
1d. Global thresholds unchanged
1e. Refresh rate unchanged
2a. Another refresh rate is stored
2b. The presets are kept after that plugin write
2c. The settings of the product are kept
2d. Favorites kept
2e. Global thresholds kept
3.  Cleanup: presets, refresh rate and thresholds are back as before

**Off:** preset and threshold removed, refresh rate restored, both tiles deleted

---

### test-remote-sources.js — keys 9–10 and 17–19

**New tiles:** remote reading (9), local reading (10), composite on the remote source (17), derived with a local and a remote slot (18), composite on the local source (19)

**Test (26 assertions):**
1a. No remote sensors without a remote source
2a. Remote source added → remote sensor listed with its source id
2b. The catalog lists Local and Remote 1
3a. The remote tile renders an image
3b. The remote tile re-renders on a value change
4a. Remote source unavailable → the tile leaves live rendering
4b. The unavailable tile no longer follows values
4c. The local tile keeps updating
5.  The tile resumes rendering after recovery
6a. The catalog of a remote tile names its source
6b. The catalog still lists the sensors of every source
6c. The catalog of the dial inspector carries the readings of one source only
7a. **Tile source** → the sensor moves to the local source, the reading stays
7b. The sensor moves back to the remote source
7c. The tile renders the remote reading again
8a. The remote-only composite tile renders
8b. The derived tile with a local and a remote slot renders
9a. Remote source gone → the derived tile with one live slot left shows the placeholder
9b. The remote-only composite tile shows the placeholder
9c. The local composite tile is unaffected
10a. The derived tile resumes rendering
10b. The remote-only composite tile resumes rendering
11a. HWiNFO gone → the open composite inspector is told HWiNFO is unavailable
11b. The local composite tile shows the placeholder
11c. The remote-only composite tile keeps following its source
11d. The open composite inspector gets its UI back

**Off:** remote source removed, mock reset, all 5 tiles deleted

---

### test-source-error-screen.js — keys 27 and 31

**New tiles:** reading on the remote source (27), reading on the local source (31)

**Test (10 assertions):**
1a. Remote source out → the error is the first thing the inspector is sent
1b. No sensor lists while the source of the tile is out
1c. The error carries the sources: Local available, Remote 1 unavailable
2a. **Tile source** on the error screen → the tile is on the local source
2b. The inspector gets the sensor lists and leaves the error
3a. Both sources out → the error first, and no sensor lists
3b. Both sources are offered, as unavailable
4a. Local tile, source out → the error first, and no sensor lists
4b. The error names the local sensor, so the inspector offers no Tile source
5.  Source back → the inspector opens on the sensor lists again

**Off:** mock reset, both tiles deleted
