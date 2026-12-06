.PHONY: up down logs check check-security check-security-assets acceptance grade

up:
	docker compose up --build -d --wait

down:
	docker compose down

logs:
	docker compose logs -f api

ifeq ($(OS),Windows_NT)
PYTHON ?= python
else
PYTHON ?= python3
endif

check:
	$(PYTHON) scripts/phase23/gates.py check

check-security:
	$(PYTHON) scripts/phase23/gates.py security

check-security-assets:
	$(PYTHON) scripts/security_gate.py --assets-only

acceptance:
	$(PYTHON) scripts/acceptance.py

grade:
	sh scripts/grade.sh
