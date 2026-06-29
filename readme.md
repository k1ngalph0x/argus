# Argus

**An AI Site Reliability Engineer that knows what it doesn't know.**

Argus watches your services, catches incidents the moment they start, and tells you _why_ — with a confidence score it actually earns. When the evidence is thin, it says **novel** and hands you investigation queries instead of confabulating a root cause. That honesty is the whole point: an SRE you can trust at 3 AM is one that admits uncertainty rather than inventing a plausible-sounding lie.

It runs as a **single Go binary** — no Kafka, no broker, no sidecars. Point a metrics source at one URL and go.

<p>
  <img alt="Go" src="https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white">
  <img alt="Single binary" src="https://img.shields.io/badge/deploy-single%20binary-22C55E">
  <img alt="Ingest" src="https://img.shields.io/badge/ingest-OTLP%20%2B%20remote__write-6366F1">
  <img alt="LLM" src="https://img.shields.io/badge/diagnosis-Claude%20Haiku%204.5-8B5CF6">
</p>

---

## Quickstart

One command to build, one to run. Bring your own Anthropic key; your telemetry never leaves the box.

```bash
# 1. put your key in a .env file at the repo root
echo "ANTHROPIC_API_KEY=sk-ant-..." > .env

# 2. build the single image (UI + API + ingest, all embedded)
docker build -t argus .

# 3. run it
docker run -p 8080:8080 --env-file .env argus
```

Open **http://localhost:8080**, click **Send test incident**, and watch Argus catch and diagnose a synthetic outage in ~30 seconds — before you wire up any real telemetry. Then point your metrics at it (see [Connecting telemetry](#connecting-telemetry)).

> Using `--env-file .env` is the reliable way to pass your key across shells (especially PowerShell, where `-e KEY=$VAR` doesn't expand the way it does in bash). A published `ghcr.io/k1ngalph0x/argus` image is coming so you can skip the build step.

---

## Table of Contents

- [The Problem](#the-problem)
- [What Makes Argus Different](#what-makes-argus-different)
- [Architecture](#architecture)
- [The Diagnosis Engine](#the-diagnosis-engine)
- [How an Incident Flows Through Argus](#how-an-incident-flows-through-argus)
- [Connecting Telemetry](#connecting-telemetry)
- [The Dashboard](#the-dashboard)
- [Tech Stack](#tech-stack)
- [Multi-Tenancy](#multi-tenancy)
- [Validation](#validation)
- [Performance](#performance)
- [Development](#development)
- [Configuration](#configuration)
- [Project Structure](#project-structure)
- [Deployment](#deployment)
- [Roadmap](#roadmap)
- [Design Notes](#design-notes)

---

## The Problem

When production breaks, the clock starts. An engineer gets paged, opens five dashboards, scrolls Slack for "did anyone deploy?", greps logs, and tries to hold a mental model of a distributed system in their head while the SLA burns. The hard part isn't the data — it's the _correlation_: which metric spike, which deploy, which log pattern actually caused this.

Existing AI tooling makes this worse, not better. An LLM asked "what caused this outage?" will **always** produce a confident answer, because that's what language models do. A confident wrong answer at 3 AM is more dangerous than no answer at all — it sends the on-call engineer down the wrong path.

Argus is built around the opposite instinct.

## What Makes Argus Different

- **It quantifies its uncertainty.** Every diagnosis carries a confidence score derived from how well five independent diagnoses actually agree — not a number the model made up.
- **It abstains.** When metrics, deploys, and logs don't line up into a coherent story, Argus returns **novel** mode with ranked hypotheses and investigation queries, instead of guessing.
- **It verifies its own conclusions.** For non-novel diagnoses, Argus generates a _verification predicate_ — a concrete, checkable assertion ("p99 on `checkout-db` exceeded 800ms within 2m of the deploy") that grounds the diagnosis in real signals.
- **Confidence is structurally capped.** The 0.92 ceiling is enforced by the response schema via tool use, not by a polite request in the prompt. The model literally cannot return 1.0.
- **It's yours to run.** Open source, self-hosted, single binary, bring-your-own-LLM-key. Your telemetry stays inside your boundary.

## Architecture

Argus is one process. Telemetry arrives over HTTP, flows through an in-process event bus into the correlation engine, and — when an anomaly fires — into the diagnosis engine. Everything below runs inside a single binary that also serves the API and the embedded dashboard.

```mermaid
flowchart TB
    subgraph sources["Telemetry Sources"]
        O["OpenTelemetryOTLP/HTTP"]
        P["Prometheusremote_write"]
        G["GitHubwebhooks"]
        L["Lokilog push"]
    end

    subgraph argus["argus — single binary :8080"]
        direction TB
        ING["HTTP ingest handlers(tokenized, multi-tenant)"]
        BUS(["in-process event bus(bounded channel)"])
        W["Rolling Window(Pebble-backed, 4h)"]
        A["EWMA Anomaly Detector5σ + burst suppression"]
        DG["Service Dependency Graph"]
        CB["Incident Candidate Builder"]

        subgraph brain["Diagnosis Engine"]
            SC["5× Self-Consistency Sampling"]
            AG["Category-Aware Aggregator"]
            VP["Verification Predicate"]
        end

        API["REST API + embedded React UI"]
    end

    CL["AnthropicClaude Haiku 4.5"]
    DB[("SQLite — incidents + projectsPebble — correlation window")]

    O --> ING
    P --> ING
    G --> ING
    L --> ING
    ING --> BUS
    BUS --> W
    W --> A
    A --> CB
    DG --> CB
    CB --> SC
    SC  CL
    SC --> AG
    AG --> VP
    VP --> DB
    DB --> API
```

There is no message broker and no inter-process coordination. The "queue" between ingest and processing is a bounded Go channel; the slow LLM work runs on its own goroutine so the API and ingest paths stay responsive. The bus sits behind an interface, so a distributed transport can be reintroduced later as a config swap — not a rewrite — if real load ever demands it.

## The Diagnosis Engine

The diagnosis engine is the part that earns the "honest" claim. Instead of a single LLM call, Argus runs **five parallel diagnoses** of the same incident, then clusters and aggregates them.

```mermaid
flowchart LR
    E["Incident Candidate(metrics + deploys + logs)"] --> S["5× parallelClaude calls"]
    S --> CL{"Do thediagnosesagree?"}
    CL -->|"strong consensus"| C["confident+ verification predicate"]
    CL -->|"partial / split"| U["uncertainranked hypotheses"]
    CL -->|"no coherent story"| N["novelinvestigation queries"]
```

- **Self-consistency sampling.** Agreement across samples _is_ the confidence signal. Five runs landing on the same root cause is strong evidence; five runs scattering is the signal to fall back to `uncertain` or `novel`.
- **Category-aware clustering.** Raw string matching breaks when artifacts are named fuzzily (`checkout-db` vs `checkout_orders_table_query_performance`). The aggregator clusters by incident category (deploy / infra / external / config) with a fallback for ambiguous service-level matches.
- **Disqualifying conditions, not penalties.** The prompt uses hard disqualifiers ("a cause that predates the incident window is disqualified as primary") rather than soft confidence nudges. This is what lets Argus dismiss a recent-but-unrelated PR in favor of a pre-existing slow query.
- **Verification predicates.** Non-novel diagnoses come with a machine-checkable PromQL assertion referencing real metrics and sensible thresholds — the seed of self-verifying remediation.

## How an Incident Flows Through Argus

1. A service's p99 latency starts climbing. Your OTel SDK or Prometheus ships the metric to Argus over HTTP.
2. The ingest handler normalizes it to a canonical `IncidentEvent`, tags it with the tenant's project ID, and publishes onto the in-process bus.
3. The EWMA detector compares the sample against the learned baseline (per `{project, service, metric}`). At ≥5σ it fires an anomaly — once per burst, thanks to in-anomaly-state suppression.
4. The candidate builder runs **event-time-anchored** window queries (anchored on the anomaly's timestamp, not wall clock) to pull recent deploys, log patterns, and related metrics for the affected service and its dependencies.
5. The candidate goes to the diagnosis engine: five parallel Claude calls → clustering → aggregation → mode decision → (if non-novel) verification predicate.
6. The incident persists to SQLite and appears on the dashboard within ~5s of the next poll.

## Connecting Telemetry

Argus needs exactly **one** metrics source to start working. GitHub and Loki are optional evidence that sharpen diagnoses from `novel` into `confident` — add them whenever you want, not upfront.

Create a project in the dashboard and it hands you pre-filled, copy-paste snippets with your token already embedded. Every URL hangs off one base on one port.

### Metrics — pick one

**OpenTelemetry (recommended).** Point any OTel SDK or Collector at Argus with one env var:

```bash
export OTEL_EXPORTER_OTLP_ENDPOINT=http://your-argus-host:8080/otlp/
export OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf
```

Metrics named per OTel semantic conventions (`http.server.request.duration`, etc.) are auto-mapped to the signals Argus detects on — you don't rename anything.

**Prometheus `remote_write`.** If you already run Prometheus with recording rules producing `error_rate` / `http_request_duration_p99`:

```yaml
remote_write:
  - url: http://your-argus-host:8080/v1//prometheus/write
```

### Evidence — optional, add later

**GitHub** (deploy correlation): add a webhook → `http://your-argus-host:8080/v1/<token>/github`, content type `application/json`, events `pull_request` + `push`.

**Loki** (log evidence): point your Promtail/Loki client at `http://your-argus-host:8080/v1/<token>/loki`.

> Connection snippets are generated from the host you actually reach Argus on (honoring `X-Forwarded-Host` / `X-Forwarded-Proto` behind a proxy), so they're correct whether you're on localhost, a raw VPS, or `https://argus.yourcompany.com`. Override explicitly with `INGEST_BASE` if needed.

## The Dashboard

The React UI is **embedded in the binary** — no separate frontend to deploy. It serves from the same origin as the API.

- **Incidents** — every diagnosed incident with mode (confident / uncertain / novel), earned confidence, category, and verification status.
- **Incident detail** — primary cause, evidence list, ranked alternatives with for/against, suggested investigation queries (for novel), the verification predicate, and the raw run stats (samples used, agreement signal).
- **Cold-start aware** — a fresh instance shows live baseline-warmup progress ("`checkout-svc` 18/30 samples") instead of a blank screen, then an all-clear monitoring state once baselines stabilize. No staring at emptiness wondering if it's working.
- **Connect** — project creation and the pre-filled onboarding snippets.

## Tech Stack

| Layer              | Technology                                                                         |
| ------------------ | ---------------------------------------------------------------------------------- |
| Language           | Go 1.25                                                                            |
| Ingest             | OTLP/HTTP (protobuf + JSON), Prometheus `remote_write`, GitHub webhooks, Loki push |
| Event transport    | In-process bounded channel (behind a swappable interface)                          |
| Correlation window | Pebble (embedded LSM, WAL-backed)                                                  |
| Store              | SQLite, WAL mode (`modernc.org/sqlite` — pure Go, no CGO)                          |
| Diagnosis          | Anthropic Claude Haiku 4.5, tool-use enforced JSON                                 |
| Frontend           | React 18, Vite, Tailwind, React Router — embedded via `go:embed`                   |
| Dev loop           | Docker Compose + Air hot-reload                                                    |
| Prod image         | Single static binary on distroless                                                 |

## Multi-Tenancy

Argus is multi-tenant end to end. A user creates a project, gets a token plus pre-filled connector snippets, points telemetry at the tokenized routes, and sees isolated incidents.

The load-bearing piece is the **baseline key**: anomaly baselines are scoped to `{ProjectID, Service, Metric}`. Without that, one tenant's error rate would poison another's notion of "normal" and silently corrupt diagnoses. Project IDs thread through the canonical event, the correlation window, and the incident store. Routes come in tokenized (`/v1/{token}/...`, `/otlp/{token}/...`) and default-project variants for the local dogfood target.

## Validation

Argus was validated before it touched live infrastructure, then dogfooded against a real distributed system, then re-verified end-to-end after the single-binary refactor.

**Synthetic + historical (the diagnosis engine):** validated across 11 fixtures spanning every incident category — clean deploys, ambiguous root-cause-vs-amplifier cases, adversarial cases (noisy unrelated PRs, red-herring logs, misleading recent PRs over pre-existing issues), plus two **real-world post-mortems** reconstructed as fixtures:

- **Cloudflare 2019** (WAF regex outage) → correctly categorized as `deploy`, BGP red-herring dismissed.
- **Cloudflare 2022** (BGP/config outage) → correctly categorized as `config`, BGP identified.

**End-to-end, post-refactor (single binary):** the discrimination behavior — confident when evidence is clear, abstaining when it isn't — holds across both ingest paths:

- Same-service deploy scenario → **`confident` 0.88**, `"5/5 samples agree"`, implicated PR named.
- No-evidence metric spike → **`novel`**, `"5/5 samples flagged as novel"`, investigation queries returned.
- OTLP ingest (`http.server.request.duration` auto-mapped) → anomaly fired at ~85σ, diagnosed `novel` with no deploy/log evidence — the honest-AI thesis holding over OpenTelemetry, not just Prometheus.

**Live dogfood:** Argus consumes real production-shape telemetry from **Atlas**, a separate 5-service Go distributed system with RED metrics and env-driven chaos injection. The first real anomaly fired at 9.14σ on `ingestion` p99 and was diagnosed end-to-end in ~14s — and, with no deploy/log evidence wired in, correctly returned `novel` rather than inventing a cause.

## Performance

Measured on real dogfood telemetry (Claude Haiku 4.5, 5× sampling):

| Metric                       | Value                                   |
| ---------------------------- | --------------------------------------- |
| Cost per incident            | ~$0.0006 (your key, your spend)         |
| Anomaly → persisted incident | ~14s (LLM-dominated)                    |
| Anomaly → on dashboard       | ~15–25s (+ 5s poll)                     |
| Sustained event throughput   | ~100 events/sec                         |
| Baseline stabilization       | ~5 min / ~30 samples per service-metric |
| Memory footprint             | small — no broker, embedded stores      |

## Development

The single binary is the production artifact; for local work you get hot-reload with the UI running separately.

### Prerequisites

- Go 1.25+, Docker Desktop, Node 20+ (for the frontend)
- `ANTHROPIC_API_KEY` in a `.env` at the repo root:

```env
ANTHROPIC_API_KEY=sk-ant-...
```

### Run (dev, hot-reload)

```bash
make up                # starts argus (single container, API + ingest on :8080)
make frontend          # in a second terminal: cd argus-ui && npm run dev → :5173
```

Set `VITE_API_BASE=http://localhost:8080` in the frontend's `.env` for dev. (In the release build the UI is embedded and uses same-origin requests — no base needed.)

### Fire a test incident

```bash
make scenario          # kafka_deploy → expect confident
make scenario-all      # all three scenarios, 30s apart
```

Watch it think:

```bash
make logs              # [skip] → [ANOMALY] → [candidate] → diagnosed → persisted
```

### Verify the ingest paths

```bash
# OTLP — replays a full baseline + spike over real OTLP/HTTP
go run ./cmd/otlp-testclient

# GitHub fixture
curl -X POST http://localhost:8080/webhooks/github \
  -H "X-GitHub-Event: pull_request" -H "Content-Type: application/json" \
  --data @test_data/fixtures/github_pr_merged.json
```

### Inspect / reset

```bash
make incidents         # recent incidents from SQLite
make db                # SQLite shell
make clean-data        # wipe SQLite + Pebble
make reset             # full reset and restart
```

### Build the release artifact (embedded UI)

```bash
docker build -t argus .
docker run -p 8080:8080 -e ANTHROPIC_API_KEY=sk-ant-... argus
# UI + API + ingest + OTLP, one port, one process
```

## Configuration

All configuration is environment variables — one process, so no per-service split.

| Variable                | Purpose                                                                       |
| ----------------------- | ----------------------------------------------------------------------------- |
| `ANTHROPIC_API_KEY`     | Diagnosis LLM auth (required)                                                 |
| `LISTEN_ADDR`           | HTTP bind address (default `:8080`)                                           |
| `ARGUS_DB`              | SQLite path — incidents + projects (default `./data/argus.db`)                |
| `WINDOW_DB`             | Pebble correlation-window path (default `./data/window.pebble`)               |
| `SERVICES_YAML`         | Service dependency graph                                                      |
| `DIAGNOSIS_PROMPT`      | Active diagnosis prompt file                                                  |
| `ARGUS_LLM_SAMPLES`     | Self-consistency sample count (default 5)                                     |
| `INGEST_BASE`           | Override for connection-snippet base URL (auto-derived from request if unset) |
| `GITHUB_WEBHOOK_SECRET` | GitHub webhook signature verification                                         |
| `CORS_ORIGINS`          | Allowed origins (dev only; irrelevant when UI is embedded)                    |

## Project Structure

```
argus/
├── cmd/
│   ├── argus/                   # the single binary: ingest → bus → correlate → diagnose → UI
│   └── otlp-testclient/         # standalone OTLP/HTTP test client
├── internal/
│   ├── event/                   # canonical IncidentEvent (single source of truth)
│   ├── bus/                     # in-process event bus (Kafka replacement)
│   ├── connectors/{otlp,prometheus,github,loki}/
│   ├── correlation/             # anomaly.go, engine.go, graph.go, window.go, types.go
│   ├── diagnosis/               # client.go (Anthropic), aggregator.go (clustering)
│   ├── demo/                    # in-process synthetic scenario generator
│   ├── project/                 # multi-tenant projects + token middleware
│   ├── api/                     # REST API handlers + connection-snippet generation
│   ├── web/                     # go:embed of the built React dashboard (dist/)
│   └── store/                   # SQLite persistence
├── argus-ui/                    # React + Vite + Tailwind dashboard
├── prompts/                     # diagnosis_v1.txt, predicate_v1.txt
├── config/services.yaml         # service dependency graph
├── test_data/
│   ├── fixtures/                # GitHub + Loki connector payloads
│   ├── incidents/               # synthetic diagnosis fixtures
│   └── postmortem/              # Cloudflare 2019/2022, Stripe
├── docker-compose.yml           # dev (hot-reload) + release + dogfood profiles
├── Dockerfile.dev               # Air hot-reload dev container
└── Dockerfile                   # multi-stage: build UI → embed → static binary
```

## Deployment

One image, one port, one volume. The release Dockerfile builds the React app, embeds it into the Go binary via `go:embed`, and ships a static binary on distroless. Pure-Go SQLite means no CGO and a tiny base image; `distroless/static` ships the CA certs the diagnosis client needs for outbound TLS to Anthropic.

```bash
docker run -d -p 8080:8080 \
  -e ANTHROPIC_API_KEY=sk-ant-... \
  -e INGEST_BASE=https://argus.yourcompany.com \
  -v argus-data:/app/data \
  ghcr.io/k1ngalph0x/argus
```

The single SQLite file plus Pebble window live on one persistent `/data` volume. Secrets are injected at runtime, never baked into the image. Behind a reverse proxy, forward `X-Forwarded-Host` / `X-Forwarded-Proto` and the connection snippets come out correct automatically.

## Roadmap

- **Histogram p99** — derive true p99 from OTLP histogram buckets (currently approximated for histogram-typed metrics)
- **GitHub + Loki in the live dogfood loop** — chaos-PR → confident diagnosis on real data
- **Hosted demo instance** — a public box running the synthetic looper so people can try it without installing
- **Baseline persistence across restarts** — replay the restored window through the detector on boot
- **Deploy dedup** — `(project, service, pr_number)` dedup so repeated demo fires can't pollute the window
- **OTLP/gRPC** — second OTLP transport if there's demand (HTTP covers the universal floor today)
- **Embedding-based semantic clustering** — replacing the category fallback
- **Streaming diagnosis** — show partial reasoning as it generates
- **Per-customer memory + post-hoc calibration** — retrieve nearest-neighbor past incidents; calibrate confidence on real outcomes
- **Postgres option** — single-implementation swap behind the store interface when one machine isn't enough

## Design Notes

- **In-process bus, not a broker.** At Argus's scale a single-partition Kafka topic bought nothing it actually used; a bounded channel gives identical FIFO ordering and backpressure with the broker — and the operational tax — deleted. The bus sits behind an interface, so a distributed transport is a future config swap, not a rewrite.
- **Single binary, by design.** Ingest, correlation, diagnosis, API, and UI run in one process. The "API stays responsive while the LLM is slow" guarantee comes from a goroutine draining the engine's output channel, not from a process boundary.
- **Event-time, not wall-clock, window queries.** Anchoring on the anomaly's own timestamp keeps correlation correct even when replaying old or backfilled events.
- **Burst suppression in the EWMA detector.** An `InAnomalyState` flag freezes baseline updates during a spike, so one outage produces one incident instead of eight, and the baseline survives the event.
- **Name-mapping at OTLP ingest.** Standard OTel semantic-convention metric names are translated to Argus's internal signals at the door, so users instrument with stock OpenTelemetry and it Just Works — no renaming, no recording-rule setup required to try the tool.
- **Derived metrics as the boundary.** Argus detects on derived signals (`error_rate`, `p99`), shielding it from per-customer instrumentation differences. OTLP users get the derivation done for them; Prometheus users already have it via recording rules.
- **Embedded UI.** The frontend is compiled into the binary, so "deploy Argus" is one `docker run`, not a frontend plus a backend plus CORS.

---

_Argus is open source. Self-host it, read the code, bring your own key. The honesty is the product — and you can verify it line by line._
