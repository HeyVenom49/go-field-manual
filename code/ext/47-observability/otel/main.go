// OpenTelemetry tracing and metrics with the real SDK. Spans go to an
// in-memory exporter here; in production you'd use the OTLP exporter and
// send them to a collector (then Jaeger, Tempo, Honeycomb, …).
package main

import (
	"context"
	"fmt"
	"net/http"
	"regexp"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

func main() {
	ctx := context.Background()

	// Setup, once in main: provider + exporter + propagator.
	exp := tracetest.NewInMemoryExporter()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exp))
	defer tp.Shutdown(ctx)
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.TraceContext{})
	tracer := otel.Tracer("shop/checkout")

	// A request: a server span with a child span for the database call.
	ctx, span := tracer.Start(ctx, "POST /checkout", trace.WithSpanKind(trace.SpanKindServer))
	span.SetAttributes(attribute.String("user.tier", "gold"))

	_, db := tracer.Start(ctx, "db INSERT orders", trace.WithSpanKind(trace.SpanKindClient))
	db.SetAttributes(attribute.String("db.system", "postgresql"))
	db.End()

	// Calling another service: the propagator writes the traceparent header.
	req, _ := http.NewRequestWithContext(ctx, "POST", "http://inventory/reserve", nil)
	otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(req.Header))
	hexID := regexp.MustCompile(`[0-9a-f]{16,32}`)
	fmt.Println("outgoing traceparent:", hexID.ReplaceAllStringFunc(req.Header.Get("traceparent"), func(s string) string {
		return fmt.Sprintf("<%d hex>", len(s))
	}))

	span.SetStatus(codes.Error, "inventory unavailable")
	span.End()

	// What the exporter received.
	spans := exp.GetSpans()
	byID := map[trace.SpanID]string{}
	for _, s := range spans {
		byID[s.SpanContext.SpanID()] = s.Name
	}
	for _, s := range spans {
		parent := byID[s.Parent.SpanID()]
		if parent == "" {
			parent = "(root)"
		}
		fmt.Printf("span %-18q kind=%-6s parent=%-16q status=%-5s attrs=%v\n",
			s.Name, s.SpanKind, parent, s.Status.Code, s.Attributes)
	}
	fmt.Println("same trace:", spans[0].SpanContext.TraceID() == spans[1].SpanContext.TraceID())

	// Metrics: a counter read back through a manual reader.
	reader := sdkmetric.NewManualReader()
	mp := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	defer mp.Shutdown(ctx)
	orders, _ := mp.Meter("shop/checkout").Int64Counter("orders.placed")
	orders.Add(ctx, 3, metric.WithAttributes(attribute.String("tier", "gold")))
	orders.Add(ctx, 1, metric.WithAttributes(attribute.String("tier", "free")))

	var rm metricdata.ResourceMetrics
	reader.Collect(ctx, &rm)
	sum := rm.ScopeMetrics[0].Metrics[0].Data.(metricdata.Sum[int64])
	total := int64(0)
	for _, dp := range sum.DataPoints {
		total += dp.Value
	}
	fmt.Printf("metric %s: %d data points (one per tier), total %d\n", rm.ScopeMetrics[0].Metrics[0].Name, len(sum.DataPoints), total)
}
