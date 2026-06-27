package tracing

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/exporters/prometheus"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	oteltrace "go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	promhttp "github.com/prometheus/client_golang/prometheus/promhttp"
)

// Config holds telemetry configuration for a service.
type Config struct {
	// ServiceName is the logical name reported in traces and metrics.
	ServiceName string
	// OTLPEnabled is the master switch for trace export. When false, no OTLP
	// exporter is created regardless of OTLPEndpoint, so the service never dials
	// a collector. Metrics export is unaffected.
	OTLPEnabled bool
	// OTLPEndpoint is the gRPC address of an OpenTelemetry collector,
	// e.g. "otel-collector:4317". Leave empty to disable trace export.
	OTLPEndpoint string
	// MetricsPort is the address for the Prometheus scrape endpoint,
	// e.g. ":9090". Leave empty to disable metrics export.
	MetricsPort string
}

// StartTracing starts a new span using the global tracer and returns the
// child context and span. Call span.End() when the operation completes.
func StartTracing(ctx context.Context, name string) (context.Context, oteltrace.Span) {
	return otel.Tracer("").Start(ctx, name)
}

// Init sets up the global OpenTelemetry trace and metrics providers.
// It returns a shutdown function that must be called before the process exits.
func Init(ctx context.Context, cfg Config) (func(context.Context) error, error) {
	res, err := resource.New(ctx,
		resource.WithAttributes(semconv.ServiceName(cfg.ServiceName)),
	)
	if err != nil {
		return nil, fmt.Errorf("create otel resource: %w", err)
	}

	// Trace export requires both the master switch and a collector endpoint;
	// otherwise fall back to a no-export provider that never dials out.
	traceEndpoint := cfg.OTLPEndpoint
	if !cfg.OTLPEnabled {
		traceEndpoint = ""
	}
	tp, err := newTraceProvider(ctx, res, traceEndpoint)
	if err != nil {
		return nil, err
	}
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	mp, err := newMeterProvider(res)
	if err != nil {
		_ = tp.Shutdown(ctx)
		return nil, err
	}
	otel.SetMeterProvider(mp)

	var metricsSrv *http.Server
	if cfg.MetricsPort != "" {
		// Allow a bare port ("9001") as well as a full address (":9001",
		// "host:9001"); http.Server.Addr needs the leading colon form.
		addr := cfg.MetricsPort
		if !strings.Contains(addr, ":") {
			addr = ":" + addr
		}
		mux := http.NewServeMux()
		mux.Handle("/metrics", promhttp.Handler())
		metricsSrv = &http.Server{Addr: addr, Handler: mux, ReadTimeout: 5 * time.Second}
		go func() {
			if err := metricsSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Printf("metrics server on %s stopped: %v", addr, err)
			}
		}()
	}

	return func(ctx context.Context) error {
		shutdownCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		_ = tp.Shutdown(shutdownCtx)
		_ = mp.Shutdown(shutdownCtx)
		if metricsSrv != nil {
			_ = metricsSrv.Shutdown(shutdownCtx)
		}
		return nil
	}, nil
}

func newTraceProvider(ctx context.Context, res *resource.Resource, endpoint string) (*sdktrace.TracerProvider, error) {
	if endpoint == "" {
		return sdktrace.NewTracerProvider(sdktrace.WithResource(res)), nil
	}

	conn, err := grpc.NewClient(endpoint, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("dial otel collector: %w", err)
	}

	exp, err := otlptracegrpc.New(ctx, otlptracegrpc.WithGRPCConn(conn))
	if err != nil {
		return nil, fmt.Errorf("create otlp trace exporter: %w", err)
	}

	return sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exp),
		sdktrace.WithResource(res),
	), nil
}

func newMeterProvider(res *resource.Resource) (*metric.MeterProvider, error) {
	exp, err := prometheus.New()
	if err != nil {
		return nil, fmt.Errorf("create prometheus exporter: %w", err)
	}
	return metric.NewMeterProvider(
		metric.WithReader(exp),
		metric.WithResource(res),
	), nil
}
