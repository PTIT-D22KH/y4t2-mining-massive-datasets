# y4t2-mining-massive-datasets
Y4T2 - Khai phá dữ liệu lớn - GV: TS Đặng Hoàng Long

## Quick start (dev)

1. Start Kafka and local services:

   docker compose -f docker-compose.dev.yml up --build

2. Build Go fast-worker locally (optional):

   cd workers/fast-worker && docker build -t grader/fast-worker .

3. API (Spring Boot) is built by the compose; API runs on http://localhost:8080 by default.

4. Submit a zip with a runnable Spring Boot fat JAR inside:

   curl -F "submission=@my_submission.zip" -F "student_id=1001" http://localhost:8080/submit

5. The Go fast-worker consumes `fast-submissions`, runs the jar in an ephemeral Docker container, waits for `/actuator/health`, and logs results to stdout.

Notes:
- This is an initial PoC. Productionizing requires Kubernetes, hardened sandboxes (gVisor/Firecracker), dependency caching, dedupe, and artifact registries as planned in `untitled:plan-gradingSystemWebProgramming.prompt.md`.
