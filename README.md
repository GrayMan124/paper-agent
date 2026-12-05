# paper-agent

<div align="center">
  <a href="https://www.aihonestybadge.com">
    <img src="https://www.aihonestybadge.com/badges/ai-assisted-small.svg" alt="AI Assisted">
  </a>
  <a href="https://opensource.org/licenses/MIT">
    <img src="https://img.shields.io/badge/License-MIT-yellow.svg" alt="License: MIT">
  </a>
</div>

**A Go pipeline that finds academic papers and verifies they exist before anyone cites them.**

LLMs are good at suggesting papers and bad at making sure they are real. `paper-agent` places a deterministic bibliographic check between a search stage and an LLM relevance reviewer, passing small JSON contracts between stages so hallucinations and off-topic hits feed back into better queries.

> **Status: work in progress.** Search, candidate translation, and Semantic Scholar verification work end to end; the Gemini relevance reviewer is wired in (WIP).

---

## Architecture

```mermaid
flowchart LR
    U([Topic + guidelines]) --> F
    subgraph cycle [Search–review loop]
        direction LR
        F["🤖 Finder<br/>plans queries"] <-->|MCP| S[["Search source"]]
        F --> T[Translate → Candidate]
        T --> V{"Verify<br/>Semantic Scholar"}
        V -->|verified| R["🤖 Reviewer<br/>Gemini relevance"]
        V -.->|rejected| F
        R -.->|feedback| F
    end
    R --> O([Accepted papers])
```

| Stage | Package | State |
|---|---|---|
| **Search** | `internal/sources/scholar` | ✅ working (keyword search via stdio MCP) |
| **Translate** | `internal/contract` | ✅ working (cleans hits → `Candidate`, saves JSON) |
| **Verify** | `internal/checker` | ✅ working (concurrent Semantic Scholar lookup, exact title match, abstract fetch) |
| **Reviewer** | `internal/checker/reviewer` | 🚧 WIP (Gemini structured JSON score + reason wired in; prompt stubbed) |
| **Finder & loop** | `internal/agent` | ⏳ planned |

### Design principles
- **Verify before judging:** Deterministic existence checks run before any LLM review, catching hallucinated citations cheaply.
- **Structured feedback:** Stages pass explicit rejection reasons (not found, title mismatch, low relevance) rather than blind retries.
- **Contract-first:** Stages communicate through `Candidate` and `Result` in `internal/contract`, validated against [`schema/`](schema/) in tests.

---

## Quick start

### Prerequisites
- Go **1.26+**
- [JackKuo666/Google-Scholar-MCP-Server](https://github.com/JackKuo666/Google-Scholar-MCP-Server) (current search backend)
- `.env` in repo root with `SEMANTIC_API=<key>` and `GOOGLE_API_KEY=<key>`

### Configure MCP (`mcp_servers.json` in repo root)
```json
{
  "mcpServers": {
    "google-scholar": {
      "command": "<python-or-uv-path>",
      "args": ["<path-to-google_scholar_server.py>"],
      "env": {}
    }
  }
}
```

### Run & test
```bash
mkdir -p results_tmp

# Search + translate only (writes results_tmp/candidates.json)
go run ./cmd/paperbot scholar -q "adversarial robustness LLM geometry" -limit 5

# End-to-end: search → translate → Semantic Scholar check → Gemini review
go run ./cmd/paperbot search_check -q "Attention is all you need" -limit 5

# Contract tests (offline)
go test ./internal/contract/...
```

---

## Project layout

```text
cmd/paperbot/                       CLI entry point (scholar, search_check, review)
internal/contract/                  Candidate / Result types, translation, JSON output
internal/sources/scholar/           MCP search client and config loader
internal/checker/                   Deterministic candidate verification orchestrator
internal/checker/semanticScholar/   Rate-limited Semantic Scholar API client
internal/checker/reviewer/          Gemini structured-output relevance scorer
schema/                             Contract example payloads used in tests
```

## Roadmap
- [x] Keyword search via MCP & `Candidate` JSON output
- [x] Deterministic Semantic Scholar verification + abstract retrieval
- [x] Initial Gemini structured-output relevance reviewer
- [ ] Replace Python scraper MCP with pure-Go search API (OpenAlex / arXiv) & expose `paperbot` as an MCP server
- [ ] DOI/arXiv ID verification + fuzzy title-similarity threshold
- [ ] Finalize reviewer prompt & offline `-fixture` support
- [ ] Finder agent, feedback loop controller, and inspection dashboard

## License
Released under the [MIT License](LICENSE).
