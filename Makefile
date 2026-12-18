BIN := activity-monitor
PREFIX ?= /usr/local
AIR ?= $(shell command -v air 2>/dev/null || echo $(shell go env GOPATH)/bin/air)

.PHONY: all build run dev test vet lint clean install uninstall deb screenshots

all: test build

build:
	mkdir -p bin
	go build -trimpath -ldflags "-s -w" -o bin/$(BIN) ./cmd/monitor

run:
	go run ./cmd/monitor

# Hot reload khi sửa file .go (dùng .air.toml).
dev:
	$(AIR) -c .air.toml

test:
	go test ./...

vet:
	go vet ./...

lint:
	golangci-lint run ./... 2>/dev/null || go vet ./...

install: build
	install -Dm755 bin/$(BIN) $(DESTDIR)$(PREFIX)/bin/$(BIN)
	install -Dm644 packaging/activity-monitor.desktop $(DESTDIR)$(PREFIX)/share/applications/activity-monitor.desktop
	install -Dm644 packaging/activity-monitor.svg $(DESTDIR)$(PREFIX)/share/icons/hicolor/scalable/apps/activity-monitor.svg

uninstall:
	rm -f $(DESTDIR)$(PREFIX)/bin/$(BIN)
	rm -f $(DESTDIR)$(PREFIX)/share/applications/activity-monitor.desktop
	rm -f $(DESTDIR)$(PREFIX)/share/icons/hicolor/scalable/apps/activity-monitor.svg

deb: build
	nfpm package --packager deb --target dist/ --config packaging/nfpm.yaml

# Developer aid: render the three tabs to PNG without a display server.
screenshots:
	SHOT=1 go test ./internal/ui -run TestRenderScreenshots -count=1
	mkdir -p docs/screenshots
	cp /tmp/monitor-shots/cpu.png docs/screenshots/cpu.png
	cp /tmp/monitor-shots/memory.png docs/screenshots/memory.png
	cp /tmp/monitor-shots/disk.png docs/screenshots/disk.png

clean:
	rm -rf bin dist
