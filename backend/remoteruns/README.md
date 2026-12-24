# remoteruns

A capped list (100) of tests run from remote regions, saved as `remote-runs.json` in the config folder so a result can be reopened offline and loaded on another computer after a sync.

`Add` stamps `updatedAt`, `Since` feeds the sync push, and `Merge` applies runs pulled from the cloud (newest `updatedAt` wins).
