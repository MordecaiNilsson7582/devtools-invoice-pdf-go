package invoice

import (
	"context"
	"errors"
	"fmt"
	"html/template"
	"strings"
	"time"
)

type BuildEvent struct {
	Pipeline string    `json:"pipeline"`
	Commit   string    `json:"commit"`
	Status   string    `json:"status"`
	At       time.Time `json:"at"`
}

type ReleaseOperation struct {
	Version     string    `json:"version"`
	Environment string    `json:"environment"`
	Status      string    `json:"status"`
	At          time.Time `json:"at"`
}

type LineItem struct {
	Description string `json:"description"`
	Quantity    int64  `json:"quantity"`
	UnitCents   int64  `json:"unit_cents"`
}

type DeveloperOrder struct {
	OrderID     string            `json:"order_id"`
	Customer    string            `json:"customer"`
	Currency    string            `json:"currency"`
	TotalCents  int64             `json:"total_cents"`
	Items       []LineItem        `json:"items"`
	Build       BuildEvent        `json:"build"`
	Release     ReleaseOperation  `json:"release"`
	Diagnostics map[string]string `json:"diagnostics"`
}

type Generator interface {
	Generate(context.Context, string, string) (GenerateResult, error)
}

type Service struct {
	PDF Generator
}

func (s Service) Create(ctx context.Context, order DeveloperOrder) (GenerateResult, error) {
	if err := validate(order); err != nil {
		return GenerateResult{}, err
	}
	html, err := render(order)
	if err != nil {
		return GenerateResult{}, err
	}
	return s.PDF.Generate(ctx, html, "developer-order-"+order.OrderID)
}

func validate(order DeveloperOrder) error {
	if strings.TrimSpace(order.OrderID) == "" || strings.TrimSpace(order.Customer) == "" {
		return errors.New("order_id and customer are required")
	}
	if order.Build.Status != "succeeded" {
		return errors.New("invoice requires a succeeded build")
	}
	if order.Release.Status != "released" {
		return errors.New("invoice requires a released operation")
	}
	var computed int64
	for _, item := range order.Items {
		if item.Quantity <= 0 || item.UnitCents < 0 || strings.TrimSpace(item.Description) == "" {
			return errors.New("each item requires a description, positive quantity, and non-negative unit_cents")
		}
		computed += item.Quantity * item.UnitCents
	}
	if len(order.Items) == 0 || computed != order.TotalCents {
		return fmt.Errorf("line total %d does not match total_cents %d", computed, order.TotalCents)
	}
	return nil
}

var invoiceTemplate = template.Must(template.New("invoice").Funcs(template.FuncMap{
	"multiply": func(a, b int64) int64 { return a * b },
	"timeText": func(v time.Time) string { return v.UTC().Format(time.RFC3339) },
}).Parse(`<!doctype html>
<html><head><meta charset="utf-8"><style>
body{font-family:Arial,sans-serif;color:#17202a;margin:42px}h1{margin-bottom:4px}table{width:100%;border-collapse:collapse;margin:24px 0}th,td{text-align:left;border-bottom:1px solid #ccd1d1;padding:9px}.num{text-align:right}.meta{color:#566573}.diagnostics{background:#f4f6f7;padding:14px}
</style></head><body>
<h1>Developer tools invoice</h1><div class="meta">Order {{.OrderID}} · {{.Customer}}</div>
<table><thead><tr><th>Item</th><th class="num">Quantity</th><th class="num">Unit</th><th class="num">Amount</th></tr></thead><tbody>
{{range .Items}}<tr><td>{{.Description}}</td><td class="num">{{.Quantity}}</td><td class="num">{{.UnitCents}}</td><td class="num">{{multiply .Quantity .UnitCents}}</td></tr>{{end}}
</tbody><tfoot><tr><th colspan="3">Total ({{.Currency}} cents)</th><th class="num">{{.TotalCents}}</th></tr></tfoot></table>
<h2>Delivery record</h2><p>Build {{.Build.Pipeline}} at {{timeText .Build.At}} · commit {{.Build.Commit}} · {{.Build.Status}}</p>
<p>Release {{.Release.Version}} to {{.Release.Environment}} at {{timeText .Release.At}} · {{.Release.Status}}</p>
{{if .Diagnostics}}<h2>Diagnostics</h2><div class="diagnostics">{{range $key, $value := .Diagnostics}}<div><strong>{{$key}}</strong>: {{$value}}</div>{{end}}</div>{{end}}
</body></html>`))

func render(order DeveloperOrder) (string, error) {
	var output strings.Builder
	if err := invoiceTemplate.Execute(&output, order); err != nil {
		return "", fmt.Errorf("render invoice: %w", err)
	}
	return output.String(), nil
}
