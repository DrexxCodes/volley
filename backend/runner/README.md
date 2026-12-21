# runner

Executes a list of requests in order for one or more iterations and collects the results.

The runner does not know how a request is sent: the caller passes an `ExecFunc`, which makes it easy to test. It supports a delay between requests, stop on first failure and cancellation, and reports every finished request through a progress callback (the UI shows these live).

A request counts as failed when it had a transport error or any failed test.
