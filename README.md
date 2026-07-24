# Seller Dashboard — Orders & Questions

Full-stack application for sellers to manage orders and buyer questions: filterable order dashboard, order detail with status transitions, question threads (reply / resolve), and an importance-ranked queue of unresolved questions with automatic seller notifications for high-priority cases.

- **Backend:** Go 1.22, standard library only (`net/http` ServeMux with method+path routing) — port `8080`
- **Frontend:** React 19 + TypeScript (strict) + Vite, TanStack Query v5, React Router v7 — port `3000`
- **Tests:** Go `testing` with `-race`, Vitest 4 + Testing Library

---

## How to run

All commands run from `frontend/`:

```bash
npm install     # also builds the Go backend (preinstall hook)
npm start       # runs backend (:8080) and frontend (:3000) concurrently
npm test        # frontend type-check + Vitest, then Go tests with -race
```

Individual scripts: `npm run client`, `npm run server`, `npm run test-frontend`, `npm run test-backend`, `npm run test-frontend:coverage`.

The frontend derives the backend URL at runtime in three levels: an explicit `VITE_API_BASE_URL` override, a `localhost:8080` fallback for non-browser contexts, and — in the hosted preview — replacing port `3000` with `8080` on `window.location`, so it works behind the HackerRank proxy without hardcoding hosts.

---

## Architecture

```
backend/
  cmd/main.go            # wiring: seeded repo (injected clock), notifier, services, handlers, CORS
  internal/
    domain/              # models, money (int64 cents), status transitions, importance scoring
    repository/          # interfaces + in-memory impl (RWMutex, deep defensive copies), seed data
    service/             # business rules: order transitions, question lifecycle, ranking
    notification/        # Notifier strategy, EmailNotifier (console), FailureAuditor
    handlers/            # HTTP routes, strict validation, error → status mapping
frontend/
  src/
    components/          # AppShell, Navbar, Badges, StateViews, accessible Tabs
    context/             # SessionContext (demo login)
    hooks/               # query keys, queries + mutations with invalidation map
    pages/               # LoginPage, DashboardPage (Orders/Questions tabs), OrderDetailPage
    utils/               # formatMoney, formatDate, orderStatus helpers (all unit-tested)
```

Layering is strict: handlers → services → repository/domain. Services depend on interfaces (repository, notifier, failure auditor, clock), which keeps every business rule testable with fakes and no HTTP involved.

### Key design decisions

**Money as integer cents.** Prices are frozen on the order as `unitPriceCents` (int64). Domain constructors validate quantity, price, and guard against overflow. No floats anywhere in money paths; the frontend formats cents with a single `Intl.NumberFormat` helper.

**Explicit order status state machine.** `pending → shipped → delivered`, `pending → cancelled`; `delivered`/`cancelled` are terminal. The service validates the transition *before* touching the repository — a dedicated test with a call-counting fake proves an illegal transition never writes.

**Question importance scoring (ambiguity handled explicitly).** The brief asked for "importance" without defining it; the formula and its weights are documented and returned per-question as a `breakdown` so the ranking is auditable, not a black box:

| Signal | Rule | Max |
|---|---|---|
| Order value | totalCents / 2500 | 40 |
| Waiting time | 2 pts per hour since creation | 35 |
| Keywords | refund/reembolso +25 · broken/damaged/roto/dañado +25 · urgent/urgente +20 · cancel/cancelado +20 — **each group counts once** (no stacking by repetition) | — |
| Product reference | question references a specific item | 10 |

Levels: **Critical ≥ 80**, **High ≥ 55**, **Medium ≥ 30**, else Low. Future-dated questions score 0 (defensive). The clock is injected, so scoring tests are deterministic. Keyword matching is bilingual (ES/EN) to reflect a LatAm marketplace.

**Notifications: Strategy + failure audit.** Creating a High/Critical question triggers `Notifier.NotifySeller`. Today that's `EmailNotifier` (console log); Slack/SMS drop in as new strategies behind the same interface. A notification failure is recorded through a `FailureAuditor` and **never breaks question creation** — notifying is secondary to persisting the buyer's question. Both paths are covered by tests with fakes.

**Ranked unresolved queue without N+1.** `ListUnresolvedQuestions` caches orders per request and sorts with `sort.SliceStable` — score descending, `CreatedAt` ascending as tie-break, so equal scores resolve oldest-first (fairness) and stably.

---

## API

| Method | Route | Notes |
|---|---|---|
| GET | `/api/health`, `/health` | liveness |
| GET | `/api/sellers/{id}/orders` | filters: `status`, `buyer` (case-insensitive), `from`, `to` |
| GET | `/api/orders/{id}` | returns `{ order, questions }` |
| PATCH | `/api/orders/{id}/status` | validates state machine |
| POST | `/api/orders/{id}/questions` | 201 → `{ question, importance }` |
| POST | `/api/questions/{id}/replies` | seller reply |
| PATCH | `/api/questions/{id}/resolve` | marks resolved |
| GET | `/api/questions/unresolved` | ranked `[{ question, order, importance }]` |

**Validation is strict by design:** `DisallowUnknownFields`, exactly one JSON object per body, dates as RFC3339 or `YYYY-MM-DD`, `from ≤ to`, status values whitelisted. Malformed input fails fast with a clear message instead of being silently coerced.

**Error mapping:** `400` invalid input · `404` not found · `422` business-rule violations ("illegal order status transition", "seller does not own order") · `500` unexpected. The seller-mismatch check (`ErrSellerMismatch`) prevents creating a question against an order under another seller's ID.

---

## Frontend behavior

- **Demo session:** login selects one of three demo sellers; `SessionContext` guards usage outside the provider. The session intentionally does **not** persist across refresh (see trade-offs).
- **Data layer:** TanStack Query with a central `queryKeys` module. Lists use `staleTime` 30s, order detail 15s. Each mutation invalidates exactly the keys it can affect (create question → order + unresolved + seller orders root; reply/resolve → order + unresolved; status update → order + seller orders root + unresolved) — coherent cache without over-fetching.
- **Accessibility:** the Orders/Questions tabs implement the full WAI-ARIA tabs pattern — `tablist`/`tab`/`tabpanel`, `aria-selected`, `aria-controls`, roving tabindex, Arrow-key navigation, Enter/Space activation — verified by keyboard-driven tests with `user-event`.
- **Responsive & print:** order tables collapse to labeled cards on mobile via `data-label`; the order detail ships a `@media print` stylesheet (actions hidden, panels kept intact) behind a native "Imprimir" button.
- **UI language:** product copy is Spanish (target user is a LatAm seller). Dates and currency intentionally render with a fixed `en-US` locale and **UTC** timezone for deterministic output across machines and tests; localizing formats to `es-CO` is a small follow-up through the same `Intl` formatters.

---

## Assumptions

- Three seeded demo sellers (electronics, tech, fashion) with orders in every status and bilingual questions, including urgent-keyword and already-resolved examples — enough to exercise filters, ranking, and notifications end to end.
- Authentication is out of scope; selecting a seller stands in for a real session.
- A single seller per order; buyers are embedded data, not accounts.

## Trade-offs (and how they would evolve)

- **In-memory repository.** Chosen for zero-setup review and honest concurrency handling (`RWMutex`, deep defensive copies on read/write so callers can never mutate stored state). The repository interface is the seam: a SQL implementation swaps in without touching services.
- **`GET /api/questions/unresolved` is global; the dashboard filters client-side by the active seller.** Consistent with demo auth, but in production this is cross-seller data exposure. Evolution: a `sellerId` query param on the endpoint, or scoping derived from the auth token once real sessions exist. Flagged deliberately rather than hidden.
- **Session not persisted on refresh.** Keeps the demo honest (no fake tokens in localStorage); real auth would replace the context internals, not the consuming components.
- **Routing evolved during development** from a minimal manual approach to React Router v7 with lazy-loaded pages and Suspense once a second page existed — complexity was added when justified, not upfront.
- **Console email notifier.** Matches the brief; the Strategy interface plus the failure auditor are the extension points for Slack/SMS.

## Testing

- **Backend:** table-driven tests (`t.Run`) across domain, service, repository, and notification, all passing under `go test -race`. Services are tested with fakes (`fakeRepository` with write counters, `fakeNotifier`, `fakeFailureAuditor`) and a fixed injected clock. Handler tests are black-box (`package handlers_test`) and discover seed data through the API itself. CORS middleware has dedicated preflight and pass-through tests.
- **Frontend:** Vitest + Testing Library. Badge variants covered exhaustively with `it.each`; Tabs tested for both mouse and keyboard interaction; state views and utility functions (`formatMoney`, `formatDate`, `orderStatus`, error-message helpers) unit-tested. Formatters pin locale and UTC so results are machine-independent.

## AI collaboration

AI assistance was used as an accelerator under my direction, per the challenge guidelines:

- **Accepted with review:** scaffolding for table-driven test suites, the ARIA tabs keyboard implementation, and the query-invalidation map — each validated against the state machine and cache semantics before merging.
- **Caught and corrected:** an AI-suggested Vite proxy config that broke `/api` resolution behind the HackerRank preview (replaced by runtime host derivation), and a misplaced `tsconfig.json` that silently excluded sources from type-checking.
- **Generated under constraints:** handler and repository tests were produced from the actual source files with explicit requirements (black-box style, `errors.Is` assertions, fixed clock), then tightened by hand where coverage gaps remained.
