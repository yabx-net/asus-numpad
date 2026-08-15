BINARY := asus-numpad

.PHONY: all build test clean install uninstall

all: build

build:
	go build -o $(BINARY) ./cmd/asus-numpad

test:
	go test ./...

clean:
	rm -f $(BINARY)

install: build
	install -Dm755 $(BINARY) /usr/local/bin/$(BINARY)
	install -Dm644 systemd/asus-numpad.service /etc/systemd/system/asus-numpad.service
	systemctl daemon-reload

uninstall:
	systemctl stop asus-numpad.service || true
	systemctl disable asus-numpad.service || true
	rm -f /usr/local/bin/$(BINARY) /etc/systemd/system/asus-numpad.service
	systemctl daemon-reload
