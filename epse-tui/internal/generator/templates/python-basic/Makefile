.PHONY: help install dev lint test

help:
	@echo "Verfügbare Befehle:"
	@echo "  make install  - Installiert Abhängigkeiten"
	@echo "  make dev      - Startet die Anwendung"
	@echo "  make lint     - Führt Ruff aus"
	@echo "  make test     - Führt Tests mit pytest aus"

install:
	pip install -r requirements.txt

dev:
	python main.py

lint:
	ruff check . --fix

test:
	pytest
