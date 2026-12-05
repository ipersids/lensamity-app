---
name: check
description: Run the CI checks from quality_check.yml (lint, format, vet, test) without the Docker image build. Use before saying a change is done or before opening a PR.
---

Run each `run:` step of the `frontend_check` and `backend_check` jobs in `.github/workflows/quality_check.yml` from its working directory (use subshells), continue on failure, and report pass/fail per step with the relevant error output. Do not auto-fix unless asked.
