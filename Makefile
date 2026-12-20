.PHONY: bundle frontend run test build mac dist mas icon
ifeq ($(shell go env GOOS),darwin)
export MACOSX_DEPLOYMENT_TARGET := 13.0
CGO_CFLAGS ?= -O2 -g
export CGO_CFLAGS += -mmacosx-version-min=$(MACOSX_DEPLOYMENT_TARGET)
GO_LINK_FLAGS := -ldflags=-extldflags=-mmacosx-version-min=$(MACOSX_DEPLOYMENT_TARGET)
endif
VERSION := $(shell cat VERSION)
frontend:
	cd frontend && npm ci && npm run build
run: frontend
	go run $(GO_LINK_FLAGS) .
test: frontend
	cd frontend && npm test
	go test $(GO_LINK_FLAGS) ./...
build: frontend
	go build $(GO_LINK_FLAGS) -trimpath -tags production -o bin/NetDots .
icon: build/NetDots.icns
build/NetDots.icns: store/app-store/icon/AppIcon-1024.png
	rm -rf build/NetDots.iconset
	mkdir -p build/NetDots.iconset
	sips -z 16 16 $< --out build/NetDots.iconset/icon_16x16.png
	sips -z 32 32 $< --out build/NetDots.iconset/icon_16x16@2x.png
	sips -z 32 32 $< --out build/NetDots.iconset/icon_32x32.png
	sips -z 64 64 $< --out build/NetDots.iconset/icon_32x32@2x.png
	sips -z 128 128 $< --out build/NetDots.iconset/icon_128x128.png
	sips -z 256 256 $< --out build/NetDots.iconset/icon_128x128@2x.png
	sips -z 256 256 $< --out build/NetDots.iconset/icon_256x256.png
	sips -z 512 512 $< --out build/NetDots.iconset/icon_256x256@2x.png
	sips -z 512 512 $< --out build/NetDots.iconset/icon_512x512.png
	sips -z 1024 1024 $< --out build/NetDots.iconset/icon_512x512@2x.png
	iconutil -c icns build/NetDots.iconset -o $@
	rm -rf build/NetDots.iconset
bundle: build icon
	rm -rf bin/NetDots.app
	mkdir -p bin/NetDots.app/Contents/MacOS bin/NetDots.app/Contents/Resources
	cp bin/NetDots bin/NetDots.app/Contents/MacOS/
	sed 's/@VERSION@/$(VERSION)/g' build/Info.plist > bin/NetDots.app/Contents/Info.plist
	plutil -lint bin/NetDots.app/Contents/Info.plist
	cp build/NetDots.icns bin/NetDots.app/Contents/Resources/
mac: bundle
	codesign --force --sign - --entitlements build/NetDots.entitlements bin/NetDots.app
dist: bundle
	mkdir -p dist
	security unlock-keychain -p "$$(cat $(HOME)/colinleefish.sync/developer-id-signing/netdots-sign.keychain-pass)" $(HOME)/Library/Keychains/netdots-sign.keychain-db
	codesign --force --options runtime --timestamp --sign "Developer ID Application: GUANGHUI LI (N4YPJBRBN4)" --keychain $(HOME)/Library/Keychains/netdots-sign.keychain-db --entitlements build/NetDots.entitlements bin/NetDots.app
	ditto -c -k --keepParent bin/NetDots.app dist/NetDots-$(VERSION)-macOS.zip
mas: bundle
	codesign --force --options runtime --entitlements build/NetDots.mas.entitlements --sign "Apple Development: GUANGHUI LI (NXYVGWZK69)" bin/NetDots.app
