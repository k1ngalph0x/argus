DATA_DIR := data

ifeq ($(OS),Windows_NT)
	EXE := .exe
else
	EXE :=
endif

.PHONY: help
help:
	@echo "Argus dev workflow (single binary):"
	@echo ""
	@echo "  make up           Start argus (single container)"
	@echo "  make down         Stop"
	@echo "  make logs         Tail argus logs"
	@echo "  make restart      Restart argus"
	@echo "  make ps           Show containers"
	@echo ""
	@echo "  make scenario     Fire kafka_deploy on the default project"
	@echo "  make scenario-all Fire all three scenarios, 30s apart"
	@echo ""
	@echo "  make incidents    Recent incidents from SQLite"
	@echo "  make db           Open SQLite shell"
	@echo ""
	@echo "  make clean-data   Wipe SQLite + Pebble"
	@echo "  make reset        Full reset and restart"
	@echo "  make frontend     Run frontend dev server"
	@echo ""
	@echo "  make build-native Build the argus binary on host"
	@echo "  make run-native   go run ./cmd/argus"

API ?= http://localhost:8080
PROJECT ?= default

.PHONY: up down restart logs ps
up:
	docker compose up -d
	@echo ""
	@echo "================================================"
	@echo " Argus running:"
	@echo "   API + ingest:  $(API)"
	@echo "   Incidents:     $(API)/api/incidents"
	@echo " Fire test:       make scenario"
	@echo " Frontend:        cd argus-ui && npm run dev"
	@echo "================================================"

down:
	docker compose down

restart:
	docker compose restart argus

logs:
	docker compose logs -f --tail=50 argus

ps:
	docker compose ps

.PHONY: scenario scenario-all
scenario:
	curl -s -X POST $(API)/api/projects/$(PROJECT)/test-incident \
		-H "Content-Type: application/json" -d '{"scenario":"kafka_deploy"}'
	@echo ""

scenario-all:
	@echo ">> kafka_deploy";    curl -s -X POST $(API)/api/projects/$(PROJECT)/test-incident -H "Content-Type: application/json" -d '{"scenario":"kafka_deploy"}'; echo
	@sleep 30
	@echo ">> external_outage"; curl -s -X POST $(API)/api/projects/$(PROJECT)/test-incident -H "Content-Type: application/json" -d '{"scenario":"external_outage"}'; echo
	@sleep 30
	@echo ">> infra_failure";   curl -s -X POST $(API)/api/projects/$(PROJECT)/test-incident -H "Content-Type: application/json" -d '{"scenario":"infra_failure"}'; echo

.PHONY: incidents db
incidents:
	@sqlite3 $(DATA_DIR)/argus.db \
		"SELECT incident_id, affected_service, mode, ROUND(confidence,2) AS conf, \
		        datetime(fired_at) AS fired \
		 FROM incidents ORDER BY fired_at DESC LIMIT 20;"

db:
	sqlite3 $(DATA_DIR)/argus.db

.PHONY: clean-data reset frontend
clean-data:
	rm -rf $(DATA_DIR)/window.pebble
	rm -f $(DATA_DIR)/argus.db $(DATA_DIR)/argus.db-shm $(DATA_DIR)/argus.db-wal
	rm -f $(DATA_DIR)/projects.db $(DATA_DIR)/projects.db-shm $(DATA_DIR)/projects.db-wal
	mkdir -p $(DATA_DIR)
	@echo ">> cleared local state"

reset:
	docker compose down -v
	$(MAKE) clean-data
	docker compose up -d
	@echo ">> full reset complete"

frontend:
	cd argus-ui && npm run dev

.PHONY: build-native run-native
build-native:
	@mkdir -p bin
	go build -o bin/argus$(EXE) ./cmd/argus

run-native:
	go run ./cmd/argus