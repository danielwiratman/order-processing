# Order Processing – Requirements & Test Basis

## Project Overview
- **Vision**: Provide a lightweight backend that accepts customer orders, persists them, and triggers downstream payment and notification workflows.
- **Primary Actor**: API client (mobile/web/frontend) submitting orders.
- **Stakeholders**: Customers, operations/support teams, downstream payment and notification services.

## Scope & Constraints
- Scope includes HTTP API, order validation, integration with Redis-backed queues, and worker stubs for payment and notification processing.
- Out of scope for this iteration: inventory management, authentication/authorization, payment provider integrations, notification channel implementations.
- External dependency: Redis 7.x reachable at `localhost:6379` (configurable in later iterations).

## Assumptions
1. Each order references exactly one item (`item_id`).
2. Order creation is idempotent per `item_id` within a short window (future enhancement).
3. Redis is used as a durable queue; failures must be surfaced to the client when writes fail.
4. Background workers will eventually consume queues but currently only need to enqueue jobs reliably.

## Functional Requirements

### FR1 – Create Order API
- **Description**: Accepts a JSON payload to create a new order and enqueue downstream work.
- **Priority**: High
- **Acceptance Criteria**:
  1. Given a payload with a non-empty `item_id`, when the client `POST`s to `/api/orders`, then the API returns `201` with a confirmation message payload `{ "message": "order created" }`.
  2. Given a payload missing `item_id` or with an empty string, when the client `POST`s to `/api/orders`, then the API returns `400` with `success=false` and a validation error referencing `item_id`.
  3. Given malformed JSON, when the client `POST`s to `/api/orders`, then the API returns `400` with `error="json unmarshal failed"`.
  4. Given Redis is unreachable when storing the order or queueing jobs, then the API returns `503` (or `500`) with a descriptive error and does not log success.
  5. API responses follow the common response schema defined in `pkg/betools` (includes `success`, `data`/`error`).

### FR2 – Order Persistence & Queueing
- **Description**: Persist the order data and enqueue tasks for payment and notification workers.
- **Priority**: High
- **Acceptance Criteria**:
  1. Order data is written to Redis (structure TBD) before responding `201`.
  2. Payment job payload (`order_id`, `item_id`) is enqueued on a dedicated Redis list/stream.
  3. Notification job payload referencing the order is enqueued on a separate Redis structure.
  4. Failures in persistence or queueing trigger an error log (`level=ERROR`, context `order_id`, root cause) and propagate as API errors.
  5. Success path logs at INFO with order details redacting sensitive data.

### FR3 – Background Worker Bootstrapping
- **Description**: Ensure payment and notification workers start with the service and remain running.
- **Priority**: Medium
- **Acceptance Criteria**:
  1. On service startup the workers log "started" and attempt to connect to Redis.
  2. Workers retry Redis connection with backoff when endpoints are unavailable.
  3. Worker failures surface structured logs at ERROR level and do not crash the HTTP server.
  4. Workers expose metrics/hooks for future health checks (placeholder logging in this iteration).

## Non-Functional Requirements
1. **Reliability**: API must handle Redis outages gracefully, avoiding panics and returning actionable errors.
2. **Observability**: Structured logs (`slog`) for every major action; include correlation ids once introduced.
3. **Performance**: Order creation must complete in <100ms average under nominal load (excluding network latency).
4. **Security**: Input validation, reject oversized bodies (>16KB) via middleware (already enforced in `BodyParser`).
5. **Maintainability**: Code structured in layers (models, service, workers); unit tests required for middleware and order service before feature completion.

## Test Basis Mapping (Shift-Left)
- **Acceptance Tests**: Derived directly from FR1–FR3 criteria; implemented as API tests using `httptest` or contract tests.
- **Unit Tests**: Cover `BodyParser` validation scenarios, order service Redis interactions (with fakes/mocks), and response helpers.
- **Component Tests**: Combine HTTP handler with in-memory Redis (`miniredis`) to validate request-to-Redis flows.
- **Static Checks**: `go vet`, `golangci-lint`, and peer review checklist covering logging, error propagation, and validation rules.

## Open Questions
1. Should duplicate `item_id` submissions be rejected or allowed with idempotent responses?
2. What Redis data structures should back jobs (lists, streams, pub/sub)?
3. Do we need a generated `order_id`, and what format should it take (UUID, ULID)?
4. Are there authentication/authorization requirements for the API?

## Next Actions
1. Confirm assumptions and resolve open questions with stakeholders.
2. Establish automated tests aligned with acceptance criteria.
3. Implement Redis write logic and job enqueueing guided by FR2.
4. Flesh out worker implementations with retry and logging behavior.
