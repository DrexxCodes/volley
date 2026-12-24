package executor

import (
	"context"

	"volley/backend/httpengine"
	"volley/backend/models"
)

// Send sends a prepared request on an existing engine, so connections are
// reused, then runs its assertions, captures and post-response script.
func Send(ctx context.Context, eng *httpengine.Engine, prep *Prepared, in Input) *models.Response {
	resp := eng.Do(ctx, prep.Spec)
	finish(resp, prep)
	if resp.Error == "" {
		postProcess(resp, prep, in)
	}
	return resp
}
