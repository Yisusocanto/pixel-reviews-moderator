# Contributing to Pixel Reviews Moderator

Thank you for your interest in contributing to **Pixel Reviews Moderator**, the Go worker service responsible for asynchronous content moderation in Pixel Reviews.

Please read our [Code of Conduct](./CODE_OF_CONDUCT.md) before participating.

---

## Finding Something to Work On

- Look for issues labeled [`good first issue`](https://github.com/Yisusocanto/pixel-reviews-moderator/labels/good%20first%20issue) if you are new to the repo.
- Look for [`help wanted`](https://github.com/Yisusocanto/pixel-reviews-moderator/labels/help%20wanted) for rule hardening, observability, and worker improvements.
- Comment on an open issue before starting work so contributors do not duplicate effort.

---

## Zero-Friction Local Setup

You do **not** need RabbitMQ, Docker, the FastAPI backend, or a Gemini API key to develop and test deterministic moderation rules (`Judge 1`), handler logic, or API client tests.

### Prerequisites

- **Go 1.27+** (matching `go.mod` and CI)

### 1. Fork, clone, and run tests

```bash
git clone https://github.com/<your-username>/pixel-reviews-moderator.git
cd pixel-reviews-moderator
go mod download
go vet ./...
go test -v -race ./...
```

### 2. Running the full worker locally (optional)

Only needed if you are testing live RabbitMQ consumption or Gemini Judge 2 integration:

```bash
cp .env.example .env
# Populate MODERATION_SERVICE_KEY, RABBITMQ_URL, API_BASE_URL, and GEMINI_API_KEY
go run ./cmd/moderation
```

---

## Architecture & Conventions

- **Entity-Agnostic Design**: The worker must stay decoupled from domain-specific database models. It consumes messages from `moderation.*.check` and sends verdicts back to `POST /internal/moderation/verdicts` with `X-Service-Key` and the original `type` field.
- **Two-Stage Evaluation Pipeline**:
  - **Judge 1 (`internal/judge/rules.go`)**: Fast, deterministic checks (spam links, repetition, leetspeak/accent normalization, blocked language, shouting) that avoid unnecessary external AI calls.
  - **Judge 2 (`internal/judge/gemini.go`)**: Context-aware AI evaluation via Gemini when Judge 1 approves or flags doubt.
- **Table-Driven Go Tests**: Add thorough unit tests (`*_test.go`) for new rules, edge cases, and false-positive prevention.
- **No Redundant Comments**: Keep Go code clean, idiomatic, and self-documenting.

---

## Git Workflow & Pull Requests

1. **Create a branch** from `main` using semantic prefixes:
   - `feat/<short-name>`, `fix/<short-name>`, `refactor/<short-name>`, `perf/<short-name>`, `test/<short-name>`, `docs/<short-name>`, `chore/<short-name>`
   - Never commit directly to `main`.
2. **Use [Conventional Commits](https://www.conventionalcommits.org/)** in English (e.g., `feat(rules): normalize zero-width characters`, `fix(config): parse worker concurrency env var`).
3. **Verify all checks locally before opening a PR** (matching GitHub Actions CI):
   ```bash
   go vet ./...
   go test -v -race ./...
   ```
4. **Open a Pull Request** against `main`, link the related issue (`Closes #<issue-number>`), and verify any AI-assisted changes thoroughly before submitting.
