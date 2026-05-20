#!/usr/bin/env bash
set -euo pipefail

if git grep -nE '(RESEARCHOPS_LLM_API_KEY|OPENAI_API_KEY)=sk-|sk-[A-Za-z0-9]{20,}|[0-9]{6,}:[A-Za-z0-9_-]{20,}|(RESEARCHOPS_S3_SECRET_ACCESS_KEY|AWS_SECRET_ACCESS_KEY)=[A-Za-z0-9/+_=.-]{20,}' -- . ':!frontend/package-lock.json'; then
	echo "tracked secret-like value found" >&2
	exit 1
fi

echo "secret scan ok"
