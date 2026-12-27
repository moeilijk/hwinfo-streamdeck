# A go.work of whoever builds plays no part: go.mod says what is built.
export GOWORK=off

GOCMD=go
# Release binaries must not depend on where or from which commit they are
# built (#126): -trimpath drops the absolute source paths, -buildvcs=false
# drops the commit stamp, so a commit that leaves the Go code alone leaves
# the binaries byte for byte the same.
GOBUILDFLAGS=-trimpath -buildvcs=false
GOBUILD=$(GOCMD) build $(GOBUILDFLAGS)
GOCLEAN=$(GOCMD) clean
GOOS?=windows
GOARCH?=amd64
GOTARGETENV=GOOS=$(GOOS) GOARCH=$(GOARCH)
# The HWiNFO shared-memory bridge is cgo; cross-compiling from Linux/WSL needs mingw-w64.
WINCC?=x86_64-w64-mingw32-gcc
CGOWINENV=CGO_ENABLED=1 CC=$(WINCC)

SDPLUGINDIR=./com.moeilijk.hwinfo.sdPlugin

PROTOS=$(wildcard ./*/**/**/*.proto)
PROTOPB=$(PROTOS:.proto=.pb.go)

# The plugin ships hwinfo.exe + hwinfo-bridge.exe; Windows only.
plugin: core-assets
	$(GOTARGETENV) $(GOBUILD) -o $(SDPLUGINDIR)/hwinfo.exe ./cmd/hwinfo_streamdeck_plugin
	$(GOTARGETENV) $(CGOWINENV) $(GOBUILD) -o $(SDPLUGINDIR)/hwinfo-bridge.exe ./cmd/hwinfo-bridge
	-@install-plugin.bat

proto: $(PROTOPB)

$(PROTOPB): $(PROTOS)
	.cache/protoc/bin/protoc \
 		--go_out=Mgrpc/service_config/service_config.proto=/internal/proto/grpc_service_config:. \
		--go-grpc_out=Mgrpc/service_config/service_config.proto=/internal/proto/grpc_service_config:. \
  		--go_opt=paths=source_relative \
		--go-grpc_opt=paths=source_relative \
		$(<)

# plugin:
# 	-@kill-streamdeck.bat
# 	@xcopy com.moeilijk.hwinfo.sdPlugin $(APPDATA)\\Elgato\\StreamDeck\\Plugins\\com.moeilijk.hwinfo.sdPlugin\\ /E /Q /Y
# 	@start-streamdeck.bat

debug: core-assets
	$(GOTARGETENV) $(GOBUILD) -o $(SDPLUGINDIR)/hwinfo.exe ./cmd/hwinfo_debugger
	-@install-plugin.bat
# @xcopy com.moeilijk.hwinfo.sdPlugin $(APPDATA)\\Elgato\\StreamDeck\\Plugins\\com.moeilijk.hwinfo.sdPlugin\\ /E /Q /Y

# scripts/core-assets.sh fetches the newest tag of streamdeck-core and puts the
# files shared with the other plugins in place. Everything that builds, tests,
# packs or deploys starts with it.
core-assets:
	bash scripts/core-assets.sh

# The checks run on the newest Node LTS (scripts/use-current-node.sh puts it on
# PATH) and stop when Go, Node or DeckBridge is behind. CI has no emulator and
# sets DECKBRIDGE_OPTIONAL=1: it keeps the Node of its own setup.
verify: core-assets
	@if [ "$(DECKBRIDGE_OPTIONAL)" = "1" ]; then $(MAKE) verify-checks; \
	else bash -c '. scripts/use-current-node.sh && exec $(MAKE) verify-checks'; fi

verify-checks:
	@unformatted="$$("$$($(GOCMD) env GOROOT)/bin/gofmt" -l $$(git ls-files '*.go'))"; \
	if [ -n "$$unformatted" ]; then echo "gofmt needed:"; echo "$$unformatted"; exit 1; fi
	$(GOTARGETENV) $(CGOWINENV) $(GOCMD) build ./...
	$(GOTARGETENV) $(GOBUILD) -o $(SDPLUGINDIR)/hwinfo.exe ./cmd/hwinfo_streamdeck_plugin
	$(GOTARGETENV) $(CGOWINENV) $(GOBUILD) -o $(SDPLUGINDIR)/hwinfo-bridge.exe ./cmd/hwinfo-bridge
	$(GOCMD) test $$($(GOCMD) list ./... 2>/dev/null | grep -v 'cmd/hwinfo_streamdeck_plugin\|cmd/hwinfo_debugger')
	[ "$(DECKBRIDGE_OPTIONAL)" = "1" ] || bash scripts/require-current-tools.sh
	bash scripts/verify-settings-pi.sh
	bash scripts/test-core-assets.sh
	python3 scripts/test-manifest-action-names.py
	bash scripts/test-av-check-files.sh
	bash scripts/test-verify-windows-package.sh
	bash scripts/test-build-release-binaries.sh
	node scripts/test-av-online-check.js
	bash scripts/test-deckbridge-lock.sh
	bash scripts/test-retry-on-vsock.sh
	bash scripts/test-defender-vm-lock.sh
	python3 scripts/test-defender-vm-summary.py
	bash scripts/test-fix-settings-title-alignment.sh
	streamdeck validate $(SDPLUGINDIR)

# The artifact carries the manifest version in its filename. Verified against
# Elgato: the Marketplace guidelines and distribution docs set no filename
# rule, the CLI's <uuid>.streamDeckPlugin is only its default output name, and
# Marketplace itself serves downloads with the version in the name.
#
# The binaries in a release are built in the pinned environment of
# scripts/release-builder (docker or podman), so they do not depend on the
# compiler versions of the machine that releases. When the project's own Go
# code is unchanged since the previous release, release-binaries.sh puts that
# release's binaries back, after checking their hashes and scanning them, so
# the hashes stay the same (#126). REBUILD_BINARIES=1 ships the fresh ones
# regardless.
release: core-assets verify
	bash scripts/build-release-binaries.sh
	bash scripts/release-binaries.sh
	-@rm -f build/com.moeilijk.hwinfo.streamDeckPlugin build/com.moeilijk.hwinfo-[0-9]*.streamDeckPlugin
	@rm -f $(SDPLUGINDIR)/hwinfo $(SDPLUGINDIR)/mock-bridge
	streamdeck pack com.moeilijk.hwinfo.sdPlugin --output build --force
	@set -e; VER=$$(python3 scripts/manifest-version.py); \
	mv build/com.moeilijk.hwinfo.streamDeckPlugin "build/com.moeilijk.hwinfo-$$VER.streamDeckPlugin"; \
	python3 scripts/verify-windows-package.py "build/com.moeilijk.hwinfo-$$VER.streamDeckPlugin"; \
	echo "artifact: build/com.moeilijk.hwinfo-$$VER.streamDeckPlugin"
	$(MAKE) av-check

# Builds both binaries from two clones of HEAD in different directories and
# fails when they differ (#126).
reproducible: core-assets
	bash scripts/check-reproducible.sh

# Rebuilds a published release from its tag in the pinned environment and
# compares the binaries with release-hashes.txt: make verify-release TAG=v3.2.0
verify-release: core-assets
	bash scripts/verify-release.sh $(TAG)

# Antivirus check of the packed artifact (issue #116): the Microsoft Defender
# engine with current definitions runs offline under wine64 and is the hard
# gate; VirusTotal, MetaDefender and OpenTIP run when their API keys are set.
# AV_CHECK_FLAGS: --upload (submit unknown files), --reanalyze (VirusTotal rescan), --offline, --update.
AV_CHECK_FLAGS?=
av-check: core-assets
	bash scripts/av-check.sh $(AV_CHECK_FLAGS)

# Version bumps are explicit. Commit/release paths must not mutate manifest.json.
bump-version: core-assets
	bash scripts/bump-manifest-version.sh
