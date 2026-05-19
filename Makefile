.PHONY: install init test test-go test-frontend test-all doctor workflow-doctor verify smoke acceptance review-status serve python-serve go-serve go-start go-stop go-status frontend-dev frontend-build daemon command health docker

PYTHON ?= python
GO ?= go
NPM ?= npm
GO_URL ?= http://127.0.0.1:18789
FRONTEND_URL ?= http://127.0.0.1:5173
CHECK_LLM ?= 0
EXPECTED_BRANCH ?= feature/go-core-personal-assistant
GO_CORE_DB ?= ../data/gateway.sqlite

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

doctor:
	PYTHON=$(PYTHON) EXPECTED_BRANCH=$(EXPECTED_BRANCH) ./scripts/doctor.sh

workflow-doctor:
	./scripts/workflow-doctor.sh

verify: doctor test-all

smoke:
	PYTHON=$(PYTHON) GO_URL=$(GO_URL) FRONTEND_URL=$(FRONTEND_URL) CHECK_LLM=$(CHECK_LLM) ./scripts/smoke.sh

acceptance: verify smoke

review-status:
	PYTHON=$(PYTHON) GO_URL=$(GO_URL) ./scripts/review-status.sh

serve: python-serve

python-serve:
	$(PYTHON) -m researchops_gateway serve --host 0.0.0.0 --port 8000

go-serve:
	cd go-core && $(GO) run ./cmd/researchops-gateway --db $(GO_CORE_DB) serve

go-start:
	GO=$(GO) GO_URL=$(GO_URL) GO_CORE_DB=$(GO_CORE_DB) ./scripts/start-go-core.sh

go-stop:
	GO_URL=$(GO_URL) ./scripts/stop-go-core.sh

go-status:
	cd go-core && $(GO) run ./cmd/researchops-gateway --db $(GO_CORE_DB) status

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
