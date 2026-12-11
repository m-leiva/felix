.PHONY: all build run test setup update install clean check fmt vet deploy verify

PM2_APP ?= felix-server

all: build

build:
	mkdir -p bin
	go build -o bin/felix ./cmd/felix

run: build
	./bin/felix

setup: build
	./bin/felix setup

install: build
	mkdir -p $(HOME)/.local/bin
	install -m 755 bin/felix $(HOME)/.local/bin/felix
	@echo "Felix instalado exitosamente en $(HOME)/.local/bin/felix"

update:
	./update.sh

test:
	go test -count=1 ./...

fmt:
	@gofmt -l . || true

vet:
	go vet ./...

check:
	@unformatted="$$(gofmt -l .)"; \
	if [ -n "$$unformatted" ]; then \
		echo "Archivos sin gofmt:"; echo "$$unformatted"; exit 1; \
	fi
	@go vet ./...
	@go test -count=1 ./...

deploy: check build install
	@if command -v pm2 >/dev/null 2>&1 && pm2 list 2>/dev/null | grep -q "$(PM2_APP)"; then \
		pm2 restart $(PM2_APP) --update-env >/dev/null; \
		echo "PM2 $(PM2_APP) reiniciado."; \
	else \
		echo "PM2 no disponible o app $(PM2_APP) no registrada."; \
	fi
	@$(MAKE) --no-print-directory verify

verify:
	@for i in 1 2 3 4 5 6 7 8 9 10; do \
		if curl -fsS -m 3 http://127.0.0.1:$${HEALTH_PORT:-8055}/healthz >/dev/null 2>&1; then \
			echo "Healthcheck OK."; exit 0; \
		fi; \
		sleep 1; \
	done; \
	echo "Healthcheck no disponible."

clean:
	rm -f bin/felix
