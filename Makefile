.PHONY: frontend run test build mac dist mas icon
export MACOSX_DEPLOYMENT_TARGET := 13.0
VERSION := 0.1.3
frontend:
	cd frontend && npm ci && npm run build
run: frontend
	go run .
test: frontend
	go test ./...
build: frontend
	go build -trimpath -tags production -o bin/NetDots .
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
mac: build icon
	rm -rf bin/NetDots.app
	mkdir -p bin/NetDots.app/Contents/MacOS bin/NetDots.app/Contents/Resources
	cp bin/NetDots bin/NetDots.app/Contents/MacOS/
	cp build/Info.plist bin/NetDots.app/Contents/
	cp build/NetDots.icns bin/NetDots.app/Contents/Resources/
	codesign --force --sign - --entitlements build/NetDots.entitlements bin/NetDots.app
dist: build icon
	rm -rf bin/NetDots.app dist
	mkdir -p bin/NetDots.app/Contents/MacOS bin/NetDots.app/Contents/Resources dist
	cp bin/NetDots bin/NetDots.app/Contents/MacOS/
	cp build/Info.plist bin/NetDots.app/Contents/
	cp build/NetDots.icns bin/NetDots.app/Contents/Resources/
	security unlock-keychain -p "$$(cat $(HOME)/colinleefish.sync/developer-id-signing/netdots-sign.keychain-pass)" $(HOME)/Library/Keychains/netdots-sign.keychain-db
	codesign --force --options runtime --timestamp --sign "Developer ID Application: GUANGHUI LI (N4YPJBRBN4)" --keychain $(HOME)/Library/Keychains/netdots-sign.keychain-db --entitlements build/NetDots.entitlements bin/NetDots.app
	ditto -c -k --keepParent bin/NetDots.app dist/NetDots-$(VERSION)-macOS.zip
mas: build icon
	rm -rf bin/NetDots.app
	mkdir -p bin/NetDots.app/Contents/MacOS bin/NetDots.app/Contents/Resources
	cp bin/NetDots bin/NetDots.app/Contents/MacOS/
	cp build/Info.plist bin/NetDots.app/Contents/
	cp build/NetDots.icns bin/NetDots.app/Contents/Resources/
	codesign --force --options runtime --entitlements build/NetDots.mas.entitlements --sign "Apple Development: GUANGHUI LI (NXYVGWZK69)" bin/NetDots.app
