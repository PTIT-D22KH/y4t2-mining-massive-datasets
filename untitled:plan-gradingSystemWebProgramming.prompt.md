## Plan: Spring Boot Grader MVP

TL;DR: Implement a hybrid fast/slow grading pipeline: prewarm container pools for quick JAR/unit test runs and prewarmed Firecracker microVMs for Dockerfile/untrusted builds, add artifact caching, prioritized Kafka queues, and SLO-based monitoring to validate latency and throughput quickly.

### Steps
1. Implement router and Kafka topics: `fast-submissions` and `slow-submissions`.
2. Build container warm pool and prewarm caches for fast-path runs.
3. Add microVM snapshot restore pipeline for slow-path Dockerfile builds.
4. Implement artifact cache/dedupe and routing rules by submission key.
5. Add Prometheus/Grafana dashboards, alerts, and SLO checks.

### Further Considerations
1. Container-first vs microVM-first? Option A: start containers + CRIU (lower complexity). Option B: add Firecracker (better isolation). Option C: adopt Judge0 only for short tasks.