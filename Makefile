.PHONY: run test build mac
run:
	go run .
test:
	go test ./...
build:
	go build -trimpath -tags production -o bin/NetDots .
mac: build
	mkdir -p bin/NetDots.app/Contents/MacOS
	cp bin/NetDots bin/NetDots.app/Contents/MacOS/
	cp build/Info.plist bin/NetDots.app/Contents/
	codesign --force --sign - bin/NetDots.app
