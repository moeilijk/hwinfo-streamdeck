# HWiNFO Stream Deck Plugin

[![Build & Test](https://github.com/moeilijk/hwinfo-streamdeck/actions/workflows/build.yml/badge.svg)](https://github.com/moeilijk/hwinfo-streamdeck/actions/workflows/build.yml)

Show live [HWiNFO64](https://www.hwinfo.com) sensor readings (temperatures, loads, clocks, fan speeds, and more) on your Elgato Stream Deck, as graphs, text, or both.

![alt text](images/demo.gif "HWiNFO64 Stream Deck Plugin Demo")

**Requirements:** Windows 10 or later, [HWiNFO64](https://www.hwinfo.com), Stream Deck software 7.1 or later. The Dial Carousel action requires a Stream Deck+.

This plugin reads HWiNFO exclusively. For Libre Hardware Monitor, remote machines, or Linux, use the [lhm-streamdeck](https://github.com/moeilijk/lhm-streamdeck) sister plugin instead.

## Coming from the original plugin (v2.0.5)

Since v3 the plugin shares its engine with the [lhm-streamdeck](https://github.com/moeilijk/lhm-streamdeck) sister project, in [streamdeck-core](https://github.com/moeilijk/streamdeck-core), and has a new plugin identity (`com.moeilijk.hwinfo`). Tiles configured with the original v2.0.5 plugin are not carried over. Uninstall the old "HWiNFO" plugin and set up your tiles again. Tiles from v3 keep working in later versions.

## Actions

- **Sensor Reading**: one reading per key with graph and/or text, custom colors, fonts, number formats, unit normalization, EMA smoothing, and per-tile update intervals
- **Composite Dashboard**: 2–4 readings on one key with overlaid graphs
- **Derived Metric**: formulas (sum, average, max, min, delta, pct) across 2–8 readings, with savable presets
- **Dial Carousel**: readings on the Stream Deck+ touch strip, with rotate-to-cycle paging, multiple overview styles, and page indicators
- **Clock**: the local time with the weekday and the date, without a sensor source
- **Settings**: polling rate, a shared global threshold library, and live connection status

All sensor pickers support search, category filtering, and favorites shared across tiles. Thresholds (colors, alert text, hysteresis, dwell, cooldown, snooze, sticky alarms) can be defined per tile or globally by sensor type.

### Composite Dashboard

The Composite Dashboard action shows 2–4 readings on one key, each in its own slot. Each slot picks its own sensor and reading and has the options of one reading: label, **Favorites**, **Display** (sizes, unit, colors, graph style, render mode and fill alpha), **Scale** (range, graph unit, format and divisor), and its own **Thresholds** and **Global Thresholds** with the full feature set described below. A slot threshold only affects the area of that slot, and its alert text is drawn under the value of the slot. Under **Whole Key** the tile sets what holds for the key as a whole: the number of slots, the render mode, line spacing, condensed font and text backdrop, the update interval, smoothing, the waiting and idle title, and the alert snooze. Slot graphs are blended so overlapping areas stay readable, with the text drawn on top.

### Derived Metric

The Derived Metric action combines 2–8 readings into one computed value: sum, average, max, min, delta (always 2 readings), or pct. Slots are filled from the sensor list or from favorites, and an "All sensors" selector fills every slot with the same sensor at once. Each slot can divide or normalize its value before the formula runs, and has its own **Favorites**. Complete setups can be saved as named presets and reloaded on any Derived Metric tile. The computed value has the sections of a reading tile: **Display**, **Timing & Smoothing**, **Scale**, **Alert Snooze**, **Thresholds** and **Global Thresholds**.

### Dial Carousel (Stream Deck+)

The Dial Carousel action turns one dial into a scrollable list of tiles:

- Rotate the dial to cycle through the pages; a "Reverse dial" option flips the direction.
- Press the dial to switch between fullscreen and an overview of neighbouring pages, rendered as stacked strips or as carousel cards.
- Tap the touch strip to snooze an active alert or clear a sticky alarm, the same as pressing a key.

The dial starts in fullscreen or in the overview (**Default view**), and the overview shows up to three pages, or two for larger previews (**Overview pages**). Pages can be added one at a time, or in bulk: **Bulk Add** creates many pages from one rule (all readings on a sensor, a numbered set such as all CPU cores, or the same reading across matching sensors), with a live preview and a name template. Each page has the full set of reading-tile settings, including its own thresholds. A threshold can be marked **Bring to front**: when it triggers, its page automatically becomes the active one. The page indicator (dots or a count, with its colour and size, and whether it shows **In fullscreen**) and the separator drawn between adjacent dials (**Width** and colour) are configurable.

**Add tile** adds a page that is a tile of the chosen kind: a reading, a **Composite Dashboard**, a **Derived Metric** or a **Clock**. Select a page in the list and the Property Inspector of that tile opens below the list, with the sections it has on a key.

**Derived** adds a Derived Metric page from a preset. The list holds the presets saved in the Property Inspector of a **Derived Metric** tile. The page gets its own copy of the preset under the name of the preset, so changing or deleting the preset later leaves the page as it is. The formula and its readings can be changed on the page itself.

### Clock tile

The **Clock** action shows the local time of the computer with the weekday above it and the date below it. It needs no sensor source and keeps running while HWiNFO is stopped. In its Property Inspector:

- **Language** – the language of the weekday and the month. The list holds the languages the plugin's font can draw, 31 at the moment, each under its own name. A key shows English until a language is chosen.
- **Time format** – `24 hour`, or `12 hour` with AM/PM next to the date.
- **Colon** – `Slow fade` fades the colon out and in over eight seconds, `Static` keeps it lit.
- **Display** – **Condensed font**, **Text backdrop**, **Text stroke**, and the colors of the background, the time and the date.

### Display options

Every graph tile can render text only, graph only, or both. The graph can be confined to the bottom part of the tile, the line thickness is adjustable, and the title and value can be drawn with an outline stroke to stay readable on top of the graph. Each tile can override the global poll interval and smooth the displayed value (EMA); thresholds always evaluate the raw value, so smoothing never delays or masks alerts.

Every tile that shows a value has these further options. On a Composite Dashboard, the options of one value are set per slot:

- **Graph style** – `Classic` is the filled graph the plugin has always drawn and stays the default. `Soft` draws a smoothed curve in the highlight colour with a fill in the foreground colour that fades toward the bottom. `Soft spectrum` draws the same curve over a fixed green, yellow and red gradient that the curve cuts off. The colours show the position within the graph range and say nothing about safe limits for the hardware. The soft styles smooth only the drawing (a five-sample filter, three pixels per reading, so a tile shows about 24 readings). The value on the tile and the alerts keep using the real readings.
- **Unit** – where the unit of the reading goes. `Next to value` is the default (`1500 RPM` on one line). `Below value` draws the unit as its own element under the value, with its own **Unit size**, **Unit offset** and **Unit color**, so a large value can sit above a small unit. `Hidden` leaves the unit out. With a **Format** set, the format output is shown as typed, so leave the unit out of the format when the unit is below or hidden. While an alert shows its text, that text takes the place of the unit.
- **Value offset** / **Unit offset** – move the value or the unit up or down, in steps of half a pixel.
- **Line spacing** – distance between the lines of a multi-line value (a format such as `%.0f\nRPM`) as a multiple of the font's line height, and between the value and a unit below it.
- **Condensed font** – draws the title, value, unit and alert text in Roboto Condensed Bold instead of DejaVu Sans Bold. More characters fit on a tile.
- **Text backdrop** – draws a soft oval in the stroke colour (the background colour when none is set) behind the text, which keeps it readable on a busy graph.
- **Waiting title** – shows the title of the tile, fitted to the key, in place of the placeholder image while there is no data yet: at startup and while the source is gone. Without a title the tile shows the label of its reading.
- **Idle title** – fades the graph and the value to that title after the tile has shown zero for the time under **Idle after** (`5s` to `1 hour`, default `10s`), and back as soon as it shows a value again. What counts is the value on the tile: 1.7 KB/s on a tile in MB/s reads 0 and is idle. Meant for readings that are only alive now and then, such as FPS. A tile with an active threshold alert keeps showing the reading. The fade takes 1.5 seconds and adds no samples to the graph.

The **Scale** section sets the range of the graph:

- **Range** – `Manual` uses the Min/Max fields. `Auto (recent history)` fits the range to the readings that are in the graph at that moment, with some padding. A tile holds 72 readings, about 72 seconds at one reading per second, and a longer **Update every** covers a longer period. `Sensor Min / Max` follows the MIN/MAX that the source has recorded for the selected sensor. Neither automatic mode says anything about safe limits for the hardware. The manual limits are kept when you switch modes, and the points already in the graph are redrawn when the range changes.

### Title behavior

- By default the tile shows the reading label reported by HWiNFO inside the graph area.
- Entering text in the Title field replaces that label; Stream Deck stores the custom string per action.
- If you enable the **Show Title** checkbox in Stream Deck's title settings, the text renders outside the graph (the standard Stream Deck caption) while the graph can be left empty.
- Clearing the Title field while **Show Title** is enabled produces an empty caption, letting you hide the text entirely when you only want the graph.

### Threshold alerts

- Add as many thresholds as you want; each can be enabled or disabled independently.
- Each threshold defines a comparison operator and value (e.g. `>= 70`). Thresholds are evaluated top to bottom and the **last match wins**; use the arrow buttons to reorder them.
- Per-threshold colors: background, foreground, highlight, value text, and alert text. The optional alert text is shown under the value and supports `{value}` and `{unit}` placeholders.
- **Hysteresis**: the reading must clear the threshold by this amount before the alert deactivates, preventing rapid on/off flicker.
- **Dwell time**: the threshold must be exceeded for this many milliseconds before the alert activates.
- **Cooldown**: after an alert clears, it cannot trigger again until this many milliseconds have passed.
- **Sticky alerts**: once triggered, the alert stays active until cleared manually by pressing the key.

Thresholds can also be defined once in the Settings action's global library, optionally scoped to a sensor type (temperature, fan, usage, and so on). Global thresholds apply to every matching tile automatically and can be suppressed per tile.

#### Alert snooze

Press the key while an alert is active to step through the snooze presets: **5m**, **15m**, **1h**, and **Until resumed**. Snoozed tiles render in a muted state with a countdown; pressing past the last preset resumes normal alert behavior. On a dial, tapping the touch strip does the same for the active page.

### Settings

The Settings action provides plugin-wide configuration: the polling rate (250 ms to 10 s), the appearance of the settings tile itself, and the global threshold library. The tile shows the current polling interval, and its Property Inspector shows the live HWiNFO connection status.

### Remote machine sensors

When HWiNFO itself monitors remote machines (its remote sensor connection, HWiNFO v7.33 or later), those machines appear as extra sources in the plugin. As soon as more than one source is present, the Sensor Reading, Composite Dashboard, Derived Metric and Dial Carousel actions have a **Source** section in their Property Inspector. **Tile source** there moves the tile to another machine: every sensor on it becomes the same sensor on that machine. A Composite or Derived tile that reads more than one machine shows `Mixed`. **Source filter** chooses the machine whose sensors the Sensor list shows, and does not change the tile until you pick a sensor from that list. A source that cannot be reached has `(unavailable)` after its name. Every action that shows readings (keys and dials) can use remote readings exactly like local ones. The shared memory does not expose remote machine names, so sources are numbered (**Remote 1**, **Remote 2**, ...) in connection order. A tile whose remote source disconnects shows an unavailable state instead of freezing on its last value, and recovers automatically when the machine reconnects. Note that the free version of HWiNFO limits remote monitoring to 12 hours of continuous runtime, just like Shared Memory Support.

Connecting a remote machine happens entirely in HWiNFO; there is nothing to configure in the plugin:

1. On the remote machine, run HWiNFO with its Sensor Status window open (minimized is fine). Click the **Network** icon at the bottom of that window ("Manage Network Connections for Remote Monitoring") to open the **Remote Center**, enable **Server Role**, and allow the connection if Windows Firewall asks.
2. On this machine, open the same Remote Center, find the remote machine with **Enumerate Network** (or enter its IP address), and click **Connect**.
3. The remote sensors now appear in your local HWiNFO sensor list, and the **Source** section appears in the plugin's Property Inspectors.

Remote monitoring is a HWiNFO feature; its official documentation is the "Remote Sensor Monitoring" chapter of `HWiNFO Manual.pdf`, found in the HWiNFO installation folder (typically `C:\Program Files\HWiNFO64`). HWiNFO publishes no separate online manual.

## Enabling Support in HWiNFO64

> If the "portable" version of HWiNFO64 gives trouble with this plugin, use the installer version.

1. Download and install HWiNFO64, if you haven't already

    [HWiNFO Website](https://www.hwinfo.com)

2. Choose "Sensors-only" mode

    ![alt text](images/sensorsonly.png "HWiNFO64 Sensors Only")

3. Click "Settings"

    ![alt text](images/clicksettings.png "HWiNFO64 Click Settings")

4. Ensure "Shared Memory Support" is checked

    ![alt text](images/sharedmemory.png "HWiNFO64 Settings")

5. Click "OK" then, "Start"

## Install and Setup the Plugin

1. Install the plugin from the [Elgato Marketplace](https://marketplace.elgato.com/product/hwinfo-ddc05aee-a12f-4d7a-a098-30f0119edd9c), or download the latest pre-compiled plugin

    [Plugin Releases](../../releases)

    A new version is on GitHub first. The Marketplace follows once Elgato has reviewed it.

    > Upgrading from v2.0.5? First uninstall the old plugin: within the Stream Deck app choose "More Actions..." (bottom-right), locate "HWiNFO" and choose "Uninstall". v3 installs as a new plugin, so old tiles are not migrated and need to be configured again.

2. Double-click to install the plugin

3. Choose "Install" when prompted by Stream Deck

4. Locate the actions under the "HWiNFO" category in the action list

    ![alt text](images/streamdeckactionlist.png "Stream Deck Action List")

5. Drag one of the actions from the list to a tile in the canvas area

    ![alt text](images/dragaction.gif "Drag Action")

6. Configure the action to display the sensor reading you wish

    ![alt text](images/configureaction.gif "Configure Action")

    > Screenshots show the v2 configuration screen; v3 adds a searchable sensor picker with categories and favorites, appearance controls, and thresholds in the same panel.

## Troubleshooting

- **Tiles show "HWiNFO Unavailable" or "Please Launch HWiNFO64"**: HWiNFO is not running, is not in Sensors-only mode, or Shared Memory Support is off. Walk through the HWiNFO setup above; if the plugin doesn't recover immediately, quit and reopen HWiNFO64.
- **Tiles stop updating after ~12 hours**: the free version of HWiNFO limits Shared Memory Support to 12 hours of continuous runtime. Restart HWiNFO (or re-enable the setting) to continue; a HWiNFO Pro license removes the limit. This is HWiNFO policy, not something the plugin can work around.
- **A tile shows the placeholder, or a dial page "Reading missing", after an upgrade or a hardware change**: the reading the tile was set to is no longer there under its id. The plugin does not switch to a reading with the same name by itself, because one sensor can have several readings with the same name. Open the tile's configuration and select the sensor and reading again.
- **Reporting a bug**: the plugin writes a log to `%APPDATA%\Elgato\StreamDeck\Plugins\com.moeilijk.hwinfo.sdPlugin\hwinfo.log`; the last lines are usually enough to pinpoint the problem. Please attach them to your issue.

## Building from source

Requires Go and a Windows C toolchain for the HWiNFO shared-memory bridge (mingw-w64 when building on Linux/WSL). Every build fetches the shared code from [streamdeck-core](https://github.com/moeilijk/streamdeck-core).

```sh
make plugin   # builds hwinfo.exe and hwinfo-bridge.exe into the .sdPlugin folder
make verify   # builds all targets, runs Go + Property Inspector tests, validates the manifest
make release  # packs build/com.moeilijk.hwinfo-X.Y.Z.streamDeckPlugin
```

### Architecture

The Stream Deck plugin (`hwinfo.exe`) talks to a sensor bridge (`hwinfo-bridge.exe`) over gRPC
([hashicorp/go-plugin](https://github.com/hashicorp/go-plugin)); the bridge reads the HWiNFO shared memory.
`cmd/mock-bridge` provides controllable mock sensors for the automated integration tests in `tests/integration/`.

## History and credits

This plugin was created by [Shayne Sweeney](https://github.com/shayne), who built it as a closed-source passion project, open-sourced it once HWiNFO opened up the shared memory interface, and maintained it through v2.0.5. In 2026 he handed the project over to me ([moeilijk](https://github.com/moeilijk)). Thanks, Shayne.

Portions of this implementation and README were drafted with AI assistance and reviewed before release.

## License

[GPL-3.0](LICENSE). The plugin was created by Shayne Sweeney and was originally unlicensed; he gave me permission to place it under GPL-3.0 when I took over maintenance in 2026.

The plugin embeds the font Roboto Condensed Bold, which is licensed under the [Apache License 2.0](https://github.com/moeilijk/streamdeck-core/blob/main/graph/fonts/LICENSE.txt). The license text ships with the plugin in `licenses/RobotoCondensed-LICENSE.txt`.

The plugin also ships the font DejaVu Sans Bold, which is licensed under the Bitstream Vera license. The license text ships with the plugin in `licenses/DejaVuSans-LICENSE.txt`.
