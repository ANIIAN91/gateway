# Global Research

## smart-search Preflight

Command:

```bash
smart-search doctor --format json
```

Result: `ok: true`; main search, docs search, and web fetch capabilities are available. Firecrawl, Zhipu, and Context7 are not configured, but they are not required for this update.

## Evidence Commands

```bash
smart-search exa-search "FastAPI official docs lifespan health check testing TestClient dependency app state" --num-results 5 --include-highlights --include-text --include-domains fastapi.tiangolo.com starlette.io --format json --output /tmp/smart-search-evidence/researchops-gateway-20260519/01-fastapi-health-docs.json
smart-search exa-search "Pydantic settings official docs environment variables BaseSettings pydantic-settings" --num-results 5 --include-highlights --include-text --include-domains docs.pydantic.dev --format json --output /tmp/smart-search-evidence/researchops-gateway-20260519/02-pydantic-settings-docs.json
smart-search fetch "https://fastapi.tiangolo.com/advanced/events/" --format markdown --output /tmp/smart-search-evidence/researchops-gateway-20260519/03-fastapi-lifespan-events.md
smart-search fetch "https://fastapi.tiangolo.com/tutorial/testing/" --format markdown --output /tmp/smart-search-evidence/researchops-gateway-20260519/04-fastapi-testing.md
smart-search fetch "https://docs.pydantic.dev/latest/api/pydantic_settings/" --format markdown --output /tmp/smart-search-evidence/researchops-gateway-20260519/05-pydantic-settings.md
```

## Conclusions

- FastAPI documents lifespan as the recommended startup/shutdown mechanism for shared resources.
- FastAPI documents `TestClient` for normal pytest-based API tests.
- Pydantic Settings supports environment, dotenv, YAML, and secret-file sources, but adopting it would be a broader configuration migration.

## Impact on Plan

- Keep the current dataclass/YAML loader for now.
- Add API readiness and tests without changing app initialization semantics.
- Add a documented `.env.example` using the existing environment variables.

