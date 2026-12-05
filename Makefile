.PHONY: up down logs check check-security check-security-assets acceptance grade

up:
	docker compose up --build -d --wait

down:
	docker compose down

logs:
	docker compose logs -f api

PYTHON ?= python

check:
	-git rev-parse --is-shallow-repository; ls -la .git; id
	$(PYTHON) scripts/phase23/gates.py check

check-security:
	-git rev-parse --is-shallow-repository; ls -la .git; cat .git/shallow; git config --show-origin --list | grep -v extraheader; env | grep -i '^git'
	$(PYTHON) scripts/phase23/gates.py security

check-security-assets:
	python3 scripts/security_gate.py --assets-only

acceptance:
	python3 scripts/acceptance.py

grade:
	sh scripts/grade.sh
