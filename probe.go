package main

import (
	"context"
	"time"

	"github.com/colinleefish/netdots/internal/monitor"
)

// Check preserves the original single-check binding for older clients.
func (c *Controller) Check(kind, target string) (int64, error) {
	return monitor.Probe(context.Background(), kind, target, 4*time.Second)
}
