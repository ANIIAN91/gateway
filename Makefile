.PHONY: install init test test-go test-frontend test-all serve python-serve go-serve go-status frontend-dev frontend-build daemon command health docker

PYTHON ?= python
GO ?= go
NPM ?= npm

install:
	$(PYTHON) -m pip install -e ".[dev]"

init:
	$(PYTHON) -m researchops_gateway init

test:
	$(PYTHON) -m pytest -q

test-go:
	cd go-core && $(GO) test ./...

test-frontend:
	cd frontend && $(NPM) run build

test-all: test test-go test-frontend

serve: python-serve

python-serve:
	$(PYTHON) -m researchops_gateway serve --host 0.0.0.0 --port 8000

go-serve:
	cd go-core && $(GO) run ./cmd/researchops-gateway --db ../data/gateway.sqlite serve

go-status:
	cd go-core && $(GO) run ./cmd/researchops-gateway --db ../data/gateway.sqlite status

frontend-dev:
	cd frontend && $(NPM) run dev

frontend-build:
	cd frontend && $(NPM) run build

daemon:
	$(PYTHON) -m researchops_gateway daemon

command:
	$(PYTHON) -m researchops_gateway command "今日任务"

health:
	$(PYTHON) -m researchops_gateway health

docker:
	docker compose up --build
