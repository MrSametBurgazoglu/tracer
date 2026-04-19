package handler_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/MrSametBurgazoglu/tracer/internal/testutil"
)

func TestHealthHandler(t *testing.T) {
	svc := testutil.NewTestService(t)
	testutil.NewTestDB(t)

	healthCheck := func(ctx context.Context) error {
		return nil
	}

	server := testutil.NewTestServer(t, svc, healthCheck)
	defer server.Close()

	resp, err := http.Get(server.URL + "/health")
	if err != nil {
		t.Fatalf("failed to make health request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected status 200, got %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("failed to read health response body: %v", err)
	}

	var healthResult map[string]string
	if err := json.Unmarshal(body, &healthResult); err != nil {
		t.Fatalf("failed to unmarshal health response: %v", err)
	}

	if healthResult["status"] != "ok" {
		t.Errorf("expected status ok, got %s", healthResult["status"])
	}
}
