# Sepirak fork

This is brody192/locomotive 0.6.6 with two patches, published as `ghcr.io/sepirakdev/locomotive`. Our Railway forwarders that send logs to PostHog run this image.

The first patch: in `otel_http` mode, when a JSON log line has a top-level `trace_id` (32 hex) and `span_id` (16 hex), the forwarder copies them into the OTLP log record's `traceId` and `spanId`. PostHog only links a log to a trace through those two fields. The original `trace_id`/`span_id` attributes stay on the record, and lines without them (or with an all-zero or non-hex id) go out exactly as before.

The second patch: with `LOCOMOTIVE_RAILWAY_API_KEY_IS_PROJECT_TOKEN=true`, the forwarder sends its Railway token as `Project-Access-Token` instead of `Authorization: Bearer`. That's the only way Railway takes a project token, which opens a single environment of a single project. Without the variable, or with `false`, nothing changes.

Branches: `sepirak` is the default branch and holds 0.6.6 + our changes. Bump `SEPIRAK_VERSION` with each change. A push to any branch publishes `sha-<short sha>` (try that on a sandbox forwarder first), and a push to `sepirak` also publishes the `SEPIRAK_VERSION` tag.

Rolling back a forwarder: set its Railway image back to `ghcr.io/brody192/locomotive:0.6.6` and redeploy.

Updating from upstream: merge the new upstream tag into `sepirak`, keep the patches, set `SEPIRAK_VERSION` to `<upstream version>-sepirak.1`.
