# Part 86 Summary

Agent scanning is now a real local import path:

- Users can create `agents/*.json` or ignored `agents/*.local.json` files with `id`, `name`, `kind`, and `capability`.
- `POST /agents/scan`, CLI `agents scan`, and the frontend `Scan Agents` button import those definitions into SQLite.
- Scanned profile IDs are stable as `file-*`, so repeated scans update existing profiles.
- Unsupported fields are rejected to keep tokens, keys, passwords, and sessions out of the registry.

Scanned Agents remain non-executing registry profiles. Work routes and remote operations still require a later audited Agent implementation.
