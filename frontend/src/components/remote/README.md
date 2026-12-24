# components/remote

The Remote window: the only part of the UI that needs a Volley account. Everything else in Volley works offline and never imports from this folder.

```
RemoteModal.tsx    window with three tabs
TunnelTab.tsx      port, name, start and stop, rules, live traffic
RulesEditor.tsx    API key, IP list, methods, CORS, headers, user agent, timeout
TunnelLogList.tsx  requests that crossed the tunnel (no bodies)
RegionsTab.tsx     run the current request from regions, results and saved runs
AccountTab.tsx     link or unlink, plan, sync, advanced server addresses
PlanSummary.tsx    the limits of the plan
limits.ts          formatting of limits (-1 is unlimited) and default rules
```

State lives in `store/cloud.ts` and the calls go through `bridge/api.ts`. Plan limits come from the server, so the UI only shows and clamps them. The relay and workers enforce them.
