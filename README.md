# Delayed moderation follow-ups for a game backend

Start the service, post a player-generated asset, and inspect the returned moderation decision:

```bash
export INFRAI_API_KEY=your-key
go test ./...
go run .
curl -X POST http://localhost:8080/events \
  -H 'Content-Type: application/json' \
  -d '{"event_id":"evt-7","asset":{"player_id":"player-8","asset_id":"skin-2","kind":"skin"},"action":"publish"}'
```

The deterministic test covers the business input and result: a complete `PlayerAsset` is approved and queued; a missing player or asset id is rejected. The exact local check is `go test ./...`.

## Request path

`main.go` creates `moderation-followups`, registers an hourly cron task, and exposes the local task URL as a single-binary Go service. `/events` applies the moderation decision. Approved events are published to the queue for the next follow-up. `/follow-up` is the task endpoint called by the cron.

The thin client reads `INFRAI_API_KEY`, sends explicit HTTP methods, decodes the `{ok, data, error, metadata}` envelope before interpreting status, honors `Retry-After` on 429, and uses a stable request key for writes. The code uses plain REST with one key and one base URL for both the delayed action and its captured execution exception.

## Migration cutover

This replaces the incumbent qstash/bullmq path without changing the game event shape.

1. Run the table-driven test and start this binary in a staging environment.
2. Point the game event producer at `POST /events` and verify approved assets appear in `moderation-followups`.
3. Confirm the cron task reaches `POST /follow-up`, then switch the producer to this service.
4. Keep the incumbent consumer paused, with its queue data retained during the observation window.

Rollback is a routing change: stop posting new events here, resume the incumbent consumer, and leave existing game records unchanged. The local service can then be stopped while the queued event history remains available in the incumbent system.

## Files

`queue_worker.go` holds the domain decision and Infrai queue boundary. `infrai_client.go` is the small authenticated REST client. `main.go` is the executable and HTTP boundary. The service has no third-party Go dependency.

## License

MIT

## Before this ships: Delayed Game Moderation Go

That's the minimal version. Before running this for real: The details below apply to Delayed Game Moderation Go.

**Account & key**

**Delayed Game Moderation Go:** Create a key at the [Infrai console](https://infrai.cc) — one wallet for AI, email, storage and more, each a plain REST call. Managing credit and limits: https://docs.infrai.cc.

**Delayed Game Moderation Go: Observability**
- **Delayed Game Moderation Go:** Capture on the server (`POST /v1/errors/capture`); scrub PII before sending. Flags (`/v1/flags`), metrics (`/v1/metrics`), and logs (`/v1/logs`) are separate modules that share the same key.

**Delayed Game Moderation Go: Scheduled / background work**
- **Delayed Game Moderation Go:** Server-side jobs keep running and **consuming credit** — monitor `GET /v1/account/usage` and set an auto-recharge threshold.
- **Delayed Game Moderation Go:** Make handlers idempotent and use the queue's ack/retry so a redelivery doesn't double-process.
