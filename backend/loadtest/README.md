# loadtest

A simple concurrent load generator for sanity checks.

Workers share one `httpengine` (and its connection pool) and hammer a single prepared request until the duration or request count is reached, or the user cancels. The result has throughput, min/avg/max, p50/p90/p95/p99, a status code histogram, error samples and a per-second series. HTTP status 400 and above and transport errors count as errors.

Dynamic variables such as `{{$guid}}` are resolved once before the test starts. For serious benchmarking use a dedicated tool.
