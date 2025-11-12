package trace

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	otelgcpexporter "github.com/GoogleCloudPlatform/opentelemetry-operations-go/exporter/trace"
	"github.com/go-logr/logr"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	otelresource "go.opentelemetry.io/otel/sdk/resource"
	otelsdktrace "go.opentelemetry.io/otel/sdk/trace"
	otelsemconv "go.opentelemetry.io/otel/semconv/v1.12.0"
	oteltrace "go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/backoff"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
	"gopkg.in/DataDog/dd-trace-go.v1/ddtrace"
	ddtracer "gopkg.in/DataDog/dd-trace-go.v1/ddtrace/tracer"

	"github.com/kajirita2002/sns/go/pkg/log"
)

const (
	TraceBackendOtel     = "otel"
	ExporterTypeDDOtel   = "ddotel"
	ExporterTypeGCPTrace = "gcptrace"
	ExporterTypeOTLP     = "otlp"

	// Default port for the Datadog Agent.
	ddtraceAgentDefaultPort = 8126
	dddogstatsdDefaultPort  = 8125

	// Default service config for gRPC with round-robin load balancing.
	roundRobinServiceConfig = `{"loadBalancingConfig": [{"round_robin":{}}]}`
)

// List of prefixes to ignore spans from Cloud Trace and Cloud Profiler.
//
//nolint:gochecknoglobals
var otelSpanNameIgnorePrefixes = []string{
	"google.devtools.cloudtrace.",
	"google.devtools.cloudprofiler.",
	"otelcol-gateway-collector.monitoring.",
}

type OtelTracer struct {
	cfg      Config
	logger   log.Logger
	provider *otelsdktrace.TracerProvider
	tracer   oteltrace.Tracer
}

func newOtelTracer(cfg Config, logger log.Logger) *OtelTracer {
	return &OtelTracer{
		cfg:    cfg,
		logger: logger.NewChildWithName("otel-tracer"),
	}
}

func (t *OtelTracer) ServiceName() string {
	return t.cfg.Service
}

func (t *OtelTracer) Backend() string {
	return TraceBackendOtel
}

func (t *OtelTracer) SupportBackend(backend string) bool {
	return backend == TraceBackendOtel
}

func (t *OtelTracer) init(ctx context.Context) {
	otel.SetTextMapPropagator(
		propagation.TraceContext{},
	)

	ol := logr.New(newOtelLogger(int(t.cfg.Otel.LogVerbosityLevel), t.logger))
	otel.SetLogger(ol)

	otel.SetErrorHandler(otel.ErrorHandlerFunc(func(err error) {
		if errors.Is(err, context.DeadlineExceeded) {
			t.logger.Info(ctx, "trace: timeout error occurred", log.Error(err))
			return
		}
		if strings.Contains(err.Error(), "unsupported sampler") {
			return
		}
		t.logger.Error(ctx, "trace: error occurred", log.Error(err))
	}))
}

func (t *OtelTracer) Start(
	ctx context.Context,
	opts ...StartTracerOption,
) error {
	t.init(ctx)

	options := &startTracerOptions{}
	for _, opt := range opts {
		opt(options)
	}

	serviceWideAttributes := []Attribute{
		otelsemconv.ServiceNameKey.String(t.cfg.Service),
		otelsemconv.ServiceVersionKey.String(t.cfg.Version),
		otelsemconv.DeploymentEnvironmentKey.String(t.cfg.ShortEnv),
	}
	if options.commitHash != "" {
		serviceWideAttributes = append(serviceWideAttributes, AttrRawString("git.commit.sha", options.commitHash))
	}
	if options.repository != "" {
		serviceWideAttributes = append(serviceWideAttributes, AttrRawString("git.repository_url", options.repository))
	}
	serviceWideAttributes = append(serviceWideAttributes, options.attributes...)

	var (
		otelCfg  = t.cfg.Otel
		resource = otelresource.NewWithAttributes(
			otelsemconv.SchemaURL,
			serviceWideAttributes...,
		)
		// 親の span の sampled flag に基づいて sampling を行う
		sampler = newOtelCustomSampler(
			otelsdktrace.ParentBased(
				otelsdktrace.TraceIDRatioBased(float64(otelCfg.SampleRate)),
				otelsdktrace.WithLocalParentSampled(otelsdktrace.AlwaysSample()),
				otelsdktrace.WithLocalParentNotSampled(otelsdktrace.NeverSample()),
				otelsdktrace.WithRemoteParentSampled(otelsdktrace.AlwaysSample()),
				otelsdktrace.WithRemoteParentNotSampled(otelsdktrace.NeverSample()),
			),
			otelSpanNameIgnorePrefixes,
		)
	)

	tracerOptions := []otelsdktrace.TracerProviderOption{
		otelsdktrace.WithResource(resource),
		otelsdktrace.WithSampler(sampler),
	}

	t.logger.Info(ctx, "starting otel tracer...", log.Any("config", t.cfg.Otel))

	if otelCfg.GcptraceExporter.Enabled {
		exporter, err := newGCPTraceExporter()
		if err != nil {
			return err
		}

		spanProcessor := newOtelSpanProcessor(otelsdktrace.NewBatchSpanProcessor(exporter))
		tracerOptions = append(tracerOptions, otelsdktrace.WithSpanProcessor(spanProcessor))
	}

	if cfg := otelCfg.DdotelExporter; cfg.Enabled {
		// OTLP (gRPC) Port: 4317
		// Datadog Agent APM Receiver Port: 8126
		agentAddr := fmt.Sprintf("%s:%d", cfg.DogstatsHost, ddtraceAgentDefaultPort)
		ddOTLPAddr := fmt.Sprintf("%s:%d", cfg.DogstatsHost, cfg.DogstatsPort)
		// Dogstatsd Port: 8125
		dddogstatsdAddr := fmt.Sprintf("%s:%d", cfg.DogstatsHost, dddogstatsdDefaultPort)

		// Start ddtrace/tracer for datadog runtime metrics
		ddtracer.Start(
			ddtracer.WithRuntimeMetrics(),
			ddtracer.WithDogstatsdAddress(dddogstatsdAddr),
			ddtracer.WithAgentAddr(agentAddr),
			ddtracer.WithLogger(ddtracerLogger{t.logger}),
			ddtracer.WithService(t.cfg.Service),
			ddtracer.WithEnv(t.cfg.ShortEnv),
			ddtracer.WithServiceVersion(t.cfg.Version),
		)

		exporter, err := newDDOtelExporter(ctx, ddOTLPAddr, t.cfg.Service)
		if err != nil {
			return err
		}

		spanProcessor := newOtelSpanProcessor(newDDOtelSpanProcessor(
			otelsdktrace.NewBatchSpanProcessor(exporter),
		))
		tracerOptions = append(tracerOptions, otelsdktrace.WithSpanProcessor(spanProcessor))
	}

	if otelCfg.OtlpExporter.Enabled {
		exporter, err := newOTLPExporter(ctx, fmt.Sprintf("%s:%d", otelCfg.OtlpExporter.CollectorHost, otelCfg.OtlpExporter.CollectorPort), t.cfg.Service, true)
		if err != nil {
			return err
		}
		spanProcessor := newOtelSpanProcessor(otelsdktrace.NewBatchSpanProcessor(exporter))

		tracerOptions = append(tracerOptions, otelsdktrace.WithSpanProcessor(spanProcessor))
	}

	t.provider = otelsdktrace.NewTracerProvider(tracerOptions...)
	// We use single tracer for all spans for the sake of simplicity.
	// In the future, if we need to create multiple tracers, we can use the provider to create them.
	t.tracer = t.provider.Tracer(t.cfg.Service)

	// Set this as the global trace provider.
	// Actually, this is not necessary since we are using MultiTracer in gopkg/appcmd to set the tracer.
	// TODO: Let's remove this if we can confirm that it is not necessary.
	otel.SetTracerProvider(t.provider)

	return nil
}

func (t *OtelTracer) Stop() {
	if t.provider == nil {
		return
	}
	var failed bool
	// Force flush before shutdown.
	ctx, cancel := context.WithTimeout(context.Background(), t.cfg.Otel.ForceFlushTimeout)
	defer cancel()

	if err := t.provider.ForceFlush(ctx); err != nil {
		failed = true
		t.logger.Error(ctx, "failed to force flush", log.Error(err))
	}

	// Shutdown the provider.
	sctx, scancel := context.WithTimeout(context.Background(), t.cfg.Otel.ShutdownTimeout)
	defer scancel()

	if err := t.provider.Shutdown(sctx); err != nil {
		failed = true
		t.logger.Error(sctx, "failed to shutdown", log.Error(err))
	}

	if !failed {
		t.logger.Info(ctx, "successfully stopped tracer")
	}
}

func (t *OtelTracer) StartSpan(ctx context.Context, spanName string, opts ...SpanStartOption) (context.Context, Span) {
	cfg := makeSpanStartConfig(opts...)

	const optsLen = 2
	otelOpts := make([]oteltrace.SpanStartOption, 0, optsLen)
	otelOpts = append(otelOpts, oteltrace.WithAttributes(cfg.attributes...))
	if cfg.newRoot {
		otelOpts = append(otelOpts, oteltrace.WithNewRoot())
	}

	ctx, span := t.tracer.Start(ctx, spanName, otelOpts...) //nolint:spancheck
	return ctx, otelSpan{span: span}                        //nolint:spancheck
}

// newOTLPExporter creates a new OTEL exporter that sends spans to the specified address
// which conforms to the OpenTelemetry Protocol (OTLP).
func newOTLPExporter(ctx context.Context, addr, serviceName string, enableDNSRoundRobin bool) (otelsdktrace.SpanExporter, error) {
	var (
		defaultBackoffMaxDelay  = 5 * time.Second
		defaultKeepaliveTime    = 30 * time.Second
		defaultKeepaliveTimeout = 10 * time.Second
	)

	bc := backoff.DefaultConfig
	bc.MaxDelay = defaultBackoffMaxDelay

	dialOptions := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUserAgent("hostservice/" + serviceName),
		grpc.WithConnectParams(grpc.ConnectParams{
			Backoff: bc,
		}),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(math.MaxInt32),
			grpc.MaxCallSendMsgSize(math.MaxInt32),
		),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                defaultKeepaliveTime,
			Timeout:             defaultKeepaliveTimeout,
			PermitWithoutStream: false,
		}),
	}
	if enableDNSRoundRobin {
		const dnsResolverScheme = "dns:///"
		dialOptions = append(dialOptions, grpc.WithDefaultServiceConfig(roundRobinServiceConfig))
		if !strings.HasPrefix(addr, dnsResolverScheme) {
			addr = dnsResolverScheme + addr
		}
	}

	conn, err := grpc.NewClient(addr, dialOptions...)
	if err != nil {
		return nil, err
	}

	exporter, err := otlptracegrpc.New(ctx, otlptracegrpc.WithGRPCConn(conn))
	if err != nil {
		return nil, err
	}

	return exporter, nil
}

// newDDOtelExporter creates a new OTEL exporter that sends spans to the DataDog Agent.
func newDDOtelExporter(ctx context.Context, addr string, serviceName string) (otelsdktrace.SpanExporter, error) {
	return newOTLPExporter(ctx, addr, serviceName, false)
}

// newGCPTraceExporter creates a new OTEL exporter that sends spans to the Google Cloud Tracing service.
func newGCPTraceExporter() (otelsdktrace.SpanExporter, error) {
	exporter, err := otelgcpexporter.New()
	if err != nil {
		return nil, err
	}
	return exporter, nil
}

var (
	_ Tracer         = (*OtelTracer)(nil)
	_ ddtrace.Logger = (*ddtracerLogger)(nil)
)

// ddtracerLogger is a logger for ddtrace/tracer.
type ddtracerLogger struct {
	log.Logger
}

func (d ddtracerLogger) Log(msg string) {
	d.Logger.Info(context.Background(), "ddtrace: "+msg)
}
