.PHONY: install init test test-go test-frontend frontend-render-check frontend-source-smoke test-all doctor workflow-doctor secret-scan verify smoke acceptance acceptance-live handoff-check review-status local-start local-stop local-restart local-status serve python-serve go-serve go-start go-stop go-status telegram-check telegram-menu-check telegram-menu-sync telegram-bot telegram-start telegram-stop llm-check s3-check bitwarden-check agents-preview agents-scan frontend-dev frontend-build daemon command health docker

PYTHON ?= python
GO ?= go
NPM ?= npm
GO_HOST ?= 127.0.0.1
GO_PORT ?= 18789
GO_ADDR ?= $(GO_HOST):$(GO_PORT)
GO_URL ?= http://$(GO_ADDR)
PYTHON_EXECUTOR_HOST ?= 127.0.0.1
PYTHON_EXECUTOR_PORT ?= 8000
PYTHON_EXECUTOR_URL ?= http://$(PYTHON_EXECUTOR_HOST):$(PYTHON_EXECUTOR_PORT)
FRONTEND_HOST ?= 127.0.0.1
FRONTEND_PORT ?= 5173
FRONTEND_URL ?= http://$(FRONTEND_HOST):$(FRONTEND_PORT)
CHECK_LLM ?= 0
EXPECTED_BRANCH ?= feature/go-core-personal-assistant
GO_CORE_DB ?= ../data/gateway.sqlite
AGENT_PROFILE_DIR ?= agents

install:
	$(PYTHON) -m pip install -e ".[dev]"

init:
	$(PYTHON) -m researchops_gateway init

test:
	$(PYTHON) -m pytest -q

test-go:
	cd go-core && $(GO) test ./...

test-frontend: frontend-build frontend-render-check

frontend-render-check:
	cd frontend && $(NPM) run render-check

frontend-source-smoke:
	PYTHON=$(PYTHON) FRONTEND_URL=$(FRONTEND_URL) GO_URL=$(GO_URL) ./scripts/frontend-source-smoke.py "$(FRONTEND_URL)" "$(GO_URL)"

test-all: test test-go test-frontend

doctor:
	PYTHON=$(PYTHON) EXPECTED_BRANCH=$(EXPECTED_BRANCH) ./scripts/doctor.sh

workflow-doctor:
	./scripts/workflow-doctor.sh

secret-scan:
	./scripts/secret-scan.sh

verify: doctor test-all

smoke:
	PYTHON=$(PYTHON) GO=$(GO) GO_URL=$(GO_URL) PYTHON_EXECUTOR_URL=$(PYTHON_EXECUTOR_URL) FRONTEND_URL=$(FRONTEND_URL) CHECK_LLM=$(CHECK_LLM) ./scripts/smoke.sh

acceptance: verify telegram-check llm-check s3-check bitwarden-check smoke

acceptance-live: local-start acceptance

handoff-check:
	PYTHON=$(PYTHON) CHECK_LLM=$(CHECK_LLM) MAKE=$(MAKE) ./scripts/handoff-check.sh

review-status:
	PYTHON=$(PYTHON) GO_URL=$(GO_URL) PYTHON_EXECUTOR_URL=$(PYTHON_EXECUTOR_URL) FRONTEND_URL=$(FRONTEND_URL) ./scripts/review-status.sh

local-start:
	PYTHON=$(PYTHON) NPM=$(NPM) GO=$(GO) GO_URL=$(GO_URL) RESEARCHOPS_GO_ADDR=$(GO_ADDR) GO_CORE_DB=$(GO_CORE_DB) PYTHON_EXECUTOR_URL=$(PYTHON_EXECUTOR_URL) PYTHON_EXECUTOR_HOST=$(PYTHON_EXECUTOR_HOST) PYTHON_EXECUTOR_PORT=$(PYTHON_EXECUTOR_PORT) FRONTEND_URL=$(FRONTEND_URL) FRONTEND_HOST=$(FRONTEND_HOST) FRONTEND_PORT=$(FRONTEND_PORT) ./scripts/start-local-stack.sh
	GO=$(GO) GO_CORE_DB=$(GO_CORE_DB) ./scripts/start-telegram-bot.sh

local-stop:
	./scripts/stop-telegram-bot.sh
	GO_URL=$(GO_URL) PYTHON_EXECUTOR_URL=$(PYTHON_EXECUTOR_URL) FRONTEND_URL=$(FRONTEND_URL) ./scripts/stop-local-stack.sh

local-restart: local-stop local-start

local-status:
	PYTHON=$(PYTHON) GO_URL=$(GO_URL) PYTHON_EXECUTOR_URL=$(PYTHON_EXECUTOR_URL) FRONTEND_URL=$(FRONTEND_URL) ./scripts/local-stack-status.sh

serve: python-serve

python-serve:
	$(PYTHON) -m researchops_gateway serve --host $(PYTHON_EXECUTOR_HOST) --port $(PYTHON_EXECUTOR_PORT)

go-serve:
	cd go-core && RESEARCHOPS_ENV_FILE=../.env RESEARCHOPS_GO_ADDR=$(GO_ADDR) $(GO) run ./cmd/researchops-gateway --db $(GO_CORE_DB) serve

go-start:
	GO=$(GO) GO_URL=$(GO_URL) RESEARCHOPS_GO_ADDR=$(GO_ADDR) GO_CORE_DB=$(GO_CORE_DB) ./scripts/start-go-core.sh

go-stop:
	GO_URL=$(GO_URL) ./scripts/stop-go-core.sh

go-status:
	cd go-core && $(GO) run ./cmd/researchops-gateway --db $(GO_CORE_DB) status

telegram-check:
	GO=$(GO) ./scripts/telegram-check.sh

telegram-menu-check:
	GO=$(GO) ./scripts/telegram-menu-check.sh

telegram-menu-sync:
	GO=$(GO) ./scripts/telegram-menu-check.sh sync

telegram-bot:
	GO=$(GO) GO_CORE_DB=$(GO_CORE_DB) ./scripts/telegram-bot.sh

telegram-start:
	GO=$(GO) GO_CORE_DB=$(GO_CORE_DB) ./scripts/start-telegram-bot.sh

telegram-stop:
	./scripts/stop-telegram-bot.sh

llm-check:
	GO=$(GO) ./scripts/llm-check.sh

s3-check:
	GO=$(GO) ./scripts/s3-check.sh

bitwarden-check:
	GO=$(GO) ./scripts/bitwarden-check.sh

agents-preview:
	cd go-core && $(GO) run ./cmd/researchops-gateway --db "$(GO_CORE_DB)" agents preview "$(abspath $(AGENT_PROFILE_DIR))"

agents-scan:
	cd go-core && $(GO) run ./cmd/researchops-gateway --db "$(GO_CORE_DB)" agents scan "$(abspath $(AGENT_PROFILE_DIR))"

frontend-dev:
	cd frontend && VITE_GATEWAY_API_URL=$(GO_URL) $(NPM) run dev -- --host $(FRONTEND_HOST) --port $(FRONTEND_PORT)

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
