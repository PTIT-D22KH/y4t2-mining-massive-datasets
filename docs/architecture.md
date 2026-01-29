# Architecture Overview

This document sketches the initial architecture for the Spring Boot grading system focused on low latency and high throughput.

Components
- Ingest API (Spring Boot) — accepts student submission metadata and artifacts.
- Router — decides fast-path vs slow-path based on submission content (JAR vs Dockerfile).
- Kafka — topics `fast-submissions` and `slow-submissions` for prioritized queues.
- Fast pool — prewarmed containers for quick JAR/unit test runs. The fast worker is implemented in Go for a lightweight, concurrent consumer and low-latency execution; it supports multi-language builds via manifest or detection (Java, Node.js, Python, Go).
- Slow pool — prewarmed Firecracker microVMs for untrusted builds and integration tests.
- Artifact Cache — Nexus/Artifactory + S3 backing for dedupe and caching.
- Monitoring — Prometheus/Grafana and alerting.
- Storage — MinIO for artifact storage and submission archives.

Fast-path flow
1. API receives submission, validates manifest.
2. Router enqueues to `fast-submissions` if runnable JAR detected.
3. Fast pool consumes and runs unit/smoke tests, returning JUnit/JSON results.

Slow-path flow
1. Router enqueues to `slow-submissions` if Dockerfile present or full build required.
2. Slow pool (microVMs) builds images, runs integration suites (Testcontainers), returns results and artifacts.

Operational notes
- Use artifact dedupe by commit hash.
- Prewarm runners with cached dependencies.
- Enforce strict timeouts and egress restrictions for runners.