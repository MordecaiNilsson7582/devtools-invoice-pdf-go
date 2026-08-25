package invoice

import (
	"context"
	"strings"
	"testing"
	"time"
)

type recordingGenerator struct {
	calls int
	html  string
	key   string
}

func (g *recordingGenerator) Generate(_ context.Context, html, key string) (GenerateResult, error) {
	g.calls++
	g.html = html
	g.key = key
	return GenerateResult{Data: []byte(`{"document":"stored"}`)}, nil
}

func TestCreateInvoiceDecision(t *testing.T) {
	base := DeveloperOrder{
		OrderID: "ord-build-1042", Customer: "Pipeline Labs", Currency: "USD", TotalCents: 4800,
		Items:       []LineItem{{Description: "CI runner minutes", Quantity: 2, UnitCents: 2400}},
		Build:       BuildEvent{Pipeline: "release-linux", Commit: "8ab72d1", Status: "succeeded", At: time.Date(2026, 8, 24, 9, 10, 0, 0, time.UTC)},
		Release:     ReleaseOperation{Version: "v1.8.0", Environment: "production", Status: "released", At: time.Date(2026, 8, 24, 9, 18, 0, 0, time.UTC)},
		Diagnostics: map[string]string{"artifact": "invoice-service-linux-amd64", "tests": "128 passed"},
	}
	tests := []struct {
		name      string
		mutate    func(*DeveloperOrder)
		wantCall  bool
		wantError string
	}{
		{name: "released build becomes invoice", mutate: func(*DeveloperOrder) {}, wantCall: true},
		{name: "running build is held", mutate: func(o *DeveloperOrder) { o.Build.Status = "running" }, wantError: "succeeded build"},
		{name: "pending release is held", mutate: func(o *DeveloperOrder) { o.Release.Status = "pending" }, wantError: "released operation"},
		{name: "mismatched aggregate is held", mutate: func(o *DeveloperOrder) { o.TotalCents++ }, wantError: "does not match"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			order := base
			tt.mutate(&order)
			generator := &recordingGenerator{}
			_, err := (Service{PDF: generator}).Create(context.Background(), order)
			if tt.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantError) {
					t.Fatalf("error = %v, want text %q", err, tt.wantError)
				}
				if generator.calls != 0 {
					t.Fatalf("generator calls = %d, want 0", generator.calls)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if generator.calls != 1 || generator.key != "developer-order-ord-build-1042" {
				t.Fatalf("call boundary = (%d, %q)", generator.calls, generator.key)
			}
			for _, text := range []string{"release-linux", "8ab72d1", "128 passed"} {
				if !strings.Contains(generator.html, text) {
					t.Errorf("rendered invoice lacks %q", text)
				}
			}
		})
	}
}
