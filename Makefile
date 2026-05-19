.PHONY: install init test serve daemon command health docker

install:
	python -m pip install -e ".[dev]"

init:
	python -m researchops_gateway init

test:
	python -m pytest -q

serve:
	python -m researchops_gateway serve --host 0.0.0.0 --port 8000

daemon:
	python -m researchops_gateway daemon

command:
	python -m researchops_gateway command "今日任务"

health:
	python -m researchops_gateway health

docker:
	docker compose up --build
