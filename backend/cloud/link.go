package cloud

import (
	"context"
	"errors"
	"net/http"
	"os"
	"runtime"
	"time"

	"volley/backend/models"
)

// StartLink begins the device flow. It asks the web app for a code, opens the
// approval page in the browser and polls in the background. onDone runs once
// when the link finished, expired, was denied or cancelled (err is nil on
// success). Starting a second link cancels the first.
func (c *Client) StartLink(ctx context.Context, openURL func(string) error, onDone func(error)) (models.LinkSession, error) {
	label, _ := os.Hostname()
	if label == "" {
		label = "Volley desktop"
	}
	var start struct {
		DeviceCode string `json:"deviceCode"`
		UserCode   string `json:"userCode"`
		VerifyURL  string `json:"verifyUrl"`
		Interval   int    `json:"interval"`
		ExpiresIn  int    `json:"expiresIn"`
	}
	err := c.request(ctx, http.MethodPost, "/api/device/start", map[string]string{
		"label": label, "platform": runtime.GOOS, "version": c.version,
	}, &start, false)
	if err != nil {
		return models.LinkSession{}, err
	}
	if start.Interval < 1 {
		start.Interval = 3
	}
	if openURL != nil {
		_ = openURL(start.VerifyURL)
	}

	pollCtx, cancel := context.WithTimeout(context.Background(), time.Duration(start.ExpiresIn)*time.Second)
	c.mu.Lock()
	if c.linkCancel != nil {
		c.linkCancel()
	}
	c.linkCancel = cancel
	c.mu.Unlock()

	go func() {
		defer func() {
			cancel()
			c.mu.Lock()
			c.linkCancel = nil
			c.mu.Unlock()
		}()
		err := c.poll(pollCtx, start.DeviceCode, time.Duration(start.Interval)*time.Second)
		if onDone != nil {
			onDone(err)
		}
	}()
	return models.LinkSession{UserCode: start.UserCode, VerifyURL: start.VerifyURL, ExpiresIn: start.ExpiresIn}, nil
}

func (c *Client) poll(ctx context.Context, code string, every time.Duration) error {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				return errors.New("the link code expired, start again")
			}
			return errors.New("linking was cancelled")
		case <-t.C:
		}
		var res struct {
			Status string `json:"status"`
			Token  string `json:"token"`
			Email  string `json:"email"`
		}
		err := c.request(ctx, http.MethodPost, "/api/device/poll", map[string]string{"deviceCode": code}, &res, false)
		var ae *apiError
		if errors.As(err, &ae) {
			switch ae.Status {
			case http.StatusGone:
				return errors.New("the link code expired, start again")
			case http.StatusForbidden:
				return errors.New("the link request was denied in the browser")
			}
			return ae
		}
		if err != nil {
			continue // offline for a moment, keep trying until the code expires
		}
		if res.Status == "approved" && res.Token != "" {
			return c.cfg.update(func(s *state) { s.Token, s.Email = res.Token, res.Email })
		}
	}
}

// CancelLink stops a link in progress.
func (c *Client) CancelLink() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.linkCancel != nil {
		c.linkCancel()
	}
}

// Unlink revokes the device token on the server (best effort) and forgets it.
func (c *Client) Unlink(ctx context.Context) error {
	if c.Linked() {
		rctx, cancel := context.WithTimeout(ctx, 6*time.Second)
		_ = c.request(rctx, http.MethodPost, "/api/device/revoke", nil, nil, true)
		cancel()
	}
	c.mu.Lock()
	c.workerURLs = map[string]string{}
	c.mu.Unlock()
	return c.cfg.update(func(s *state) {
		s.Token, s.Email, s.PlanSlug, s.PlanName, s.DevAccess = "", "", "", "", false
		s.Limits = models.PlanLimits{}
		s.LastSync = 0
	})
}
