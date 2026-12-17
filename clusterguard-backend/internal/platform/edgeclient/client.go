// Copyright (c) 2026 ClusterGuard Contributors
// Licensed under the Apache License, Version 2.0.

package edgeclient

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct{ URL, Token string }

func (c Client) Send(ctx context.Context, device, command string) error {
	if c.URL == "" {
		return errors.New("EDGE_URL belum diatur")
	}
	req, err := http.NewRequestWithContext(ctx, "POST", c.URL+"/devices/"+url.PathEscape(device)+"/command", strings.NewReader(`{"command":"`+command+`"}`))
	if err != nil {
		return err
	}
	req.Header.Set("X-Edge-Token", c.Token)
	res, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		return errors.New(res.Status)
	}
	return nil
}
