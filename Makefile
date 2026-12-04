COMPOSE := docker compose -f e2e/docker-compose.yml
export FIRESTORE_PORT ?= 8681
export MONGO_PORT ?= 27017

.PHONY: build vet lint vuln test e2e e2e-up e2e-down

build:
	go build ./...

vet:
	go vet ./...

lint:
	golangci-lint run ./...

vuln:
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

test:
	go test ./...

e2e-up:
	$(COMPOSE) up -d --wait mongo
	$(COMPOSE) up -d firestore
	@echo "waiting for firestore emulator..."; \
	for i in $$(seq 1 60); do curl -sf http://localhost:$(FIRESTORE_PORT) >/dev/null && exit 0; sleep 2; done; \
	echo "firestore emulator did not start"; exit 1

e2e-down:
	$(COMPOSE) down -v

# Runs the end-to-end suite against MongoDB and the Firestore emulator.
e2e: e2e-up
	FIRESTORE_EMULATOR_HOST=localhost:$(FIRESTORE_PORT) MONGO_URL=mongodb://localhost:$(MONGO_PORT) \
		go test -tags e2e -count=1 -v ./e2e/... ; status=$$?; $(MAKE) e2e-down; exit $$status
