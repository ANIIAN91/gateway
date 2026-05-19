# Part 20 Summary

## Completed Work

The repeatable smoke command now uses structured JSON assertions instead of text key matching.

## Produced Files

- `scripts/smoke.sh`
- `docs/ACCEPTANCE.md`

## Verification

- `make smoke CHECK_LLM=1 PYTHON=.venv/bin/python` returned `smoke ok`.

## Status Sentence

第二十部分完成，smoke 验证已升级为结构化 JSON 断言。
