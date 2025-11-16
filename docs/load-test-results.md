Load testing results (k6)

How to run:
- Ensure service is up: docker-compose up --build
- Run: BASE_URL=http://localhost:8080 k6 run scripts/load_test.js

Report template (fill after run):
- Baseline (5 RPS, 90s):
  - http_req_duration p50: ___ ms, p95: ___ ms, p99: ___ ms
  - http_errors rate: ___
  - business_409_conflicts: ___
- Spike (→50 RPS):
  - http_req_duration p95: ___ ms, p99: ___ ms
  - http_errors rate: ___
- Endpoint latencies (avg):
  - create: ___ ms
  - reassign: ___ ms
  - merge: ___ ms
  - getUser: ___ ms
  - getTeam: ___ ms
  - bulkDeactivate: ___ ms

SLI verdict:
- p95 < 300 ms on baseline: YES/NO
- error rate < 0.1%: YES/NO


