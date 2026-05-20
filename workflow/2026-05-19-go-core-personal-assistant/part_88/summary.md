# Part 88 Summary

Agent scan preview now shows the detected local profile list in the frontend:

- `Agent File Scan` includes total files plus detected profile rows when `GET /agents/scan` returns valid profiles.
- Each detected row shows profile name, kind/capability, and source file path.
- Render-check proves the detected profile list appears in `AgentPanel`.
