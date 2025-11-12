package trace

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	otelsdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	otelsemconv "go.opentelemetry.io/otel/semconv/v1.12.0"
)

func TestDDOtelSpanProcessor(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		name               string
		inputAttributes    []attribute.KeyValue
		expectedAttributes map[attribute.Key]attribute.Value
		spanName           string
		spanStatus         codes.Code
		spanStatusDesc     string
	}{
		{
			name: "Rename standard attributes",
			inputAttributes: []attribute.KeyValue{
				otelsemconv.ContainerIDKey.String("container-id"),
				otelsemconv.CloudProviderKey.String("cloud-provider"),
				otelsemconv.K8SContainerNameKey.String("k8s-container-name"),
			},
			expectedAttributes: map[attribute.Key]attribute.Value{
				"container_id":        attribute.StringValue("container-id"),
				"cloud_provider":      attribute.StringValue("cloud-provider"),
				"kube_container_name": attribute.StringValue("k8s-container-name"),
			},
			spanStatus: codes.Ok,
		},
		{
			name: "Keep custom attribute",
			inputAttributes: []attribute.KeyValue{
				AttrString("process", "process-name"), // custom attribute
			},
			expectedAttributes: map[attribute.Key]attribute.Value{
				"sns.process": attribute.StringValue("process-name"),
			},
			spanStatus: codes.Ok,
		},
		{
			name: "Mix of standard and custom attributes",
			inputAttributes: []attribute.KeyValue{
				otelsemconv.ContainerIDKey.String("c1"),
				AttrString("custom", "v1"),
			},
			expectedAttributes: map[attribute.Key]attribute.Value{
				"container_id": attribute.StringValue("c1"),
				"sns.custom":   attribute.StringValue("v1"),
			},
			spanStatus: codes.Ok,
		},
		{
			name:               "No attributes",
			inputAttributes:    []attribute.KeyValue{},
			expectedAttributes: map[attribute.Key]attribute.Value{},
			spanStatus:         codes.Ok,
		},
		{
			name:            "Error Status - Adds error attributes",
			inputAttributes: []attribute.KeyValue{},
			expectedAttributes: map[attribute.Key]attribute.Value{
				"error.type":    attribute.StringValue("internal"), // Corrected expected value
				"error.message": attribute.StringValue("span error description"),
			},
			spanStatus:     codes.Error,
			spanStatusDesc: "span error description",
		},
		{
			name: "Error Status with Other Attributes",
			inputAttributes: []attribute.KeyValue{
				otelsemconv.ContainerIDKey.String("error-container"),
			},
			expectedAttributes: map[attribute.Key]attribute.Value{
				"error.type":    attribute.StringValue("internal"), // Corrected expected value
				"error.message": attribute.StringValue("another error"),
				"container_id":  attribute.StringValue("error-container"), // Renamed attribute
			},
			spanStatus:     codes.Error,
			spanStatusDesc: "another error",
		},
		{
			name: "OK Status - No error attributes",
			inputAttributes: []attribute.KeyValue{
				otelsemconv.ContainerIDKey.String("ok-container"),
			},
			expectedAttributes: map[attribute.Key]attribute.Value{
				"container_id": attribute.StringValue("ok-container"), // Renamed attribute
			},
			spanStatus:     codes.Ok,
			spanStatusDesc: "",
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			exporter := tracetest.NewInMemoryExporter()
			tracerProvider := otelsdktrace.NewTracerProvider(
				otelsdktrace.WithSpanProcessor(
					newDDOtelSpanProcessor(
						otelsdktrace.NewSimpleSpanProcessor(exporter),
					),
				),
			)
			t.Cleanup(func() {
				if err := tracerProvider.Shutdown(context.Background()); err != nil {
					t.Error(err)
				}
			})

			spanName := "test"
			if tc.spanName != "" {
				spanName = tc.spanName
			}
			_, span := tracerProvider.Tracer("test").Start(context.Background(), spanName)
			span.SetAttributes(tc.inputAttributes...)
			if tc.spanStatus != codes.Unset {
				span.SetStatus(tc.spanStatus, tc.spanStatusDesc)
			}
			span.End()

			spans := exporter.GetSpans()

			// Verify expected attributes
			for key, expectedValue := range tc.expectedAttributes {
				actualValue := getSpanAttributeByName(t, spans, key)
				assert.NotEqual(t, attribute.Value{}, actualValue, "[%s] Expected attribute key '%s' not found", tc.name, key)
				assert.Equal(t, expectedValue, actualValue, "[%s] Attribute value mismatch for key '%s'", tc.name, key)
			}

			// Verify no unexpected error attributes for non-error spans
			if tc.spanStatus != codes.Error {
				assert.Equal(t, attribute.Value{}, getSpanAttributeByName(t, spans, "error.type"), "[%s] Unexpected 'error.type' attribute", tc.name)
				assert.Equal(t, attribute.Value{}, getSpanAttributeByName(t, spans, "error.message"), "[%s] Unexpected 'error.message' attribute", tc.name)
				assert.Equal(t, attribute.Value{}, getSpanAttributeByName(t, spans, "error.stack"), "[%s] Unexpected 'error.stack' attribute", tc.name)
			}
		})
	}
}

func TestDDotelSpanProcessor_chopStack(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		stack []byte
		want  string
	}{
		{
			name: "google cloud storage error stack",
			stack: []byte(`goroutine 353 [running]:
runtime/debug.Stack()
	GOROOT/src/runtime/debug/stack.go:26 +0x5e
github.com/kajirita2002/sns/go/pkg/trace.(*ddotelSpanProcessor).OnEnd(0xc000e3f160, {0x3551ad0, 0xc034f6c2a0})
	external/com_github_abema_abema_backend_gopkg/trace/tracer_otel_dd_span_processor.go:50 +0xe7
github.com/kajirita2002/sns/go/pkg/trace.(*otelSpanProcessor).OnEnd(0xc000e3f170, {0x35520b8, 0xc034f6a680})
	external/com_github_abema_abema_backend_gopkg/trace/tracer_otel_span_processor.go:50 +0x558
go.opentelemetry.io/otel/sdk/trace.(*recordingSpan).End(0xc01454cb40, {0x0, 0x0, 0x0?})
	external/io_opentelemetry_go_otel_sdk/trace/span.go:504 +0xb25
cloud.google.com/go/internal/trace.EndSpan({0x352f520, 0xc034e8c8d0}, {0x34ed7c0, 0x52e04e0})
	external/com_google_cloud_go/internal/trace/trace.go:138 +0x12e
cloud.google.com/go/storage.(*ObjectHandle).Attrs.func1()
	external/com_google_cloud_go_storage/storage.go:1023 +0x26
cloud.google.com/go/storage.(*ObjectHandle).Attrs(0xc0014fc380, {0x352f520?, 0xc034e8c1b0?})
	external/com_google_cloud_go_storage/storage.go:1029 +0x407
github.com/kajirita2002/sns/go/services/user-targeting/repository/storage.(*Cache).Lock(0xc0001293c0, {0x352f520, 0xc034e8c1b0}, {0xc02b686930, 0x24}, 0x1bf08eb000)
	go/services/user-targeting/repository/storage/cache.go:80 +0x73
github.com/kajirita2002/sns/go/services/user-targeting/usecase.(*UsecaseImpl).RefreshPromotionCache(0xc000b5ee00, {0x352f520, 0xc034e8c1b0}, 0xc000efbd70)
	go/services/user-targeting/usecase/promotion_cache.go:60 +0x483
github.com/kajirita2002/sns/go/services/user-targeting/cmd/server.(*app).startRefresher.func3.1(0xc000d41188, {0x352fc18, 0xc000d46740}, 0xc043858070, {0x3570f80, 0xc000b5ee00}, 0xc000efbd70)
	go/services/user-targeting/cmd/server/refresher.go:67 +0x27d
github.com/kajirita2002/sns/go/services/user-targeting/cmd/server.(*app).startRefresher.func3()
	go/services/user-targeting/cmd/server/refresher.go:85 +0xbc
github.com/kajirita2002/sns/go/pkg/recoverable.Go.func1()
	go/pkg/recoverable/recoverable.go:23 +0x34
created by github.com/kajirita2002/sns/go/pkg/recoverable.Go in goroutine 1
	go/pkg/recoverable/recoverable.go:17 +0x4f
`),
			want: `goroutine 353 [running]:
runtime/debug.Stack()
	GOROOT/src/runtime/debug/stack.go:26 +0x5e
cloud.google.com/go/storage.(*ObjectHandle).Attrs.func1()
	external/com_google_cloud_go_storage/storage.go:1023 +0x26
cloud.google.com/go/storage.(*ObjectHandle).Attrs(0xc0014fc380, {0x352f520?, 0xc034e8c1b0?})
	external/com_google_cloud_go_storage/storage.go:1029 +0x407
github.com/kajirita2002/sns/go/services/user-targeting/repository/storage.(*Cache).Lock(0xc0001293c0, {0x352f520, 0xc034e8c1b0}, {0xc02b686930, 0x24}, 0x1bf08eb000)
	go/services/user-targeting/repository/storage/cache.go:80 +0x73
github.com/kajirita2002/sns/go/services/user-targeting/usecase.(*UsecaseImpl).RefreshPromotionCache(0xc000b5ee00, {0x352f520, 0xc034e8c1b0}, 0xc000efbd70)
	go/services/user-targeting/usecase/promotion_cache.go:60 +0x483
github.com/kajirita2002/sns/go/services/user-targeting/cmd/server.(*app).startRefresher.func3.1(0xc000d41188, {0x352fc18, 0xc000d46740}, 0xc043858070, {0x3570f80, 0xc000b5ee00}, 0xc000efbd70)
	go/services/user-targeting/cmd/server/refresher.go:67 +0x27d
github.com/kajirita2002/sns/go/services/user-targeting/cmd/server.(*app).startRefresher.func3()
	go/services/user-targeting/cmd/server/refresher.go:85 +0xbc
github.com/kajirita2002/sns/go/pkg/recoverable.Go.func1()
	go/pkg/recoverable/recoverable.go:23 +0x34
created by github.com/kajirita2002/sns/go/pkg/recoverable.Go in goroutine 1
	go/pkg/recoverable/recoverable.go:17 +0x4f
`,
		},
		{
			name: "redis error stack",
			stack: []byte(`goroutine 27727477 [running]:
runtime/debug.Stack()
	GOROOT/src/runtime/debug/stack.go:26 +0x5e
github.com/kajirita2002/sns/go/pkg/trace.(*ddotelSpanProcessor).OnEnd(0xc000a861e0, {0x27a66d8, 0xc0162fa930})
	external/com_github_abema_abema_backend_gopkg/trace/tracer_otel_dd_span_processor.go:50 +0xe7
github.com/kajirita2002/sns/go/pkg/trace.(*otelSpanProcessor).OnEnd(0xc000a861f0, {0x27a6a20, 0xc0142cc680})
	external/com_github_abema_abema_backend_gopkg/trace/tracer_otel_span_processor.go:50 +0x558
go.opentelemetry.io/otel/sdk/trace.(*recordingSpan).End(0xc015b47c20, {0x0, 0x0, 0x0?})
	external/io_opentelemetry_go_otel_sdk/trace/span.go:504 +0xb25
github.com/redis/go-redis/extra/redisotel/v9.(*tracingHook).ProcessHook.func1({0x278d7a8, 0xc0162fa6c0}, {0x279cf08, 0xc015a73dc0})
	external/com_github_redis_go_redis_extra_redisotel_v9/tracing.go:130 +0x879
github.com/kajirita2002/sns/go/pkg/metric/redismetric/v9.(*MetricsHook).ProcessHook.func1({0x278d7a8?, 0xc0162fa6c0?}, {0x279cf08, 0xc015a73dc0})
	external/com_github_abema_abema_go_kit_v2/metric/redismetric/v9/hook.go:44 +0x38
github.com/redis/go-redis/v9.(*hooksMixin).processHook(...)
	external/com_github_redis_go_redis_v9/redis.go:190
github.com/redis/go-redis/v9.(*ClusterClient).Process(0xc012516cf8?, {0x278d7a8?, 0xc0162fa6c0?}, {0x279cf08, 0xc015a73dc0})
	external/com_github_redis_go_redis_v9/osscluster.go:939 +0x38
github.com/redis/go-redis/v9.cmdable.HMGet(...)
	external/com_github_redis_go_redis_v9/hash_commands.go:105
github.com/kajirita2002/sns/go/services/user-stats/repository/redis.(*Client).BatchGetEvents(0xc004c9fe30, {0x278d7a8, 0xc0162fa6c0}, {0xc0131ca3d0, 0xe}, {0x3d27040, 0x0, 0x0})
	go/services/user-stats/repository/redis/event.go:70 +0x9d6
github.com/kajirita2002/sns/go/services/user-stats/usecase.(*UsecaseImpl).ListEvents(0xc000d22c40, {0x278d7a8, 0xc0162fa6c0}, 0xc00db4b380)
	go/services/user-stats/usecase/event.go:131 +0x1f5
github.com/kajirita2002/sns/go/services/user-stats/gateway/grpc.(*Service).ListEvents(0xc000c07620, {0x278d7a8, 0xc0162fa6c0}, 0xc0127c7e30)
	go/services/user-stats/gateway/grpc/event.go:38 +0x185
github.com/kajirita2002/sns/protogo/userstats/api._UserStats_ListEvents_Handler.func1({0x278d7a8?, 0xc0162fa6c0?}, {0x22bab80?, 0xc0127c7e30?})
	external/com_github_abema_abema_backend_protogo/userstats/api/user_stats_grpc.pb.go:405 +0xcb
github.com/kajirita2002/sns/go/services/user-stats/cmd/server.(*app).startGrpcServer.(*app).newGrpcInterceptor.func4({0x278d7a8, 0xc0162fa5a0}, {0x22bab80, 0xc0127c7e30}, 0xc014c5b180, 0xc0142ce138)
	go/services/user-stats/cmd/server/grpc.go:96 +0x1b9
google.golang.org/grpc.getChainUnaryHandler.func1({0x278d7a8, 0xc0162fa5a0}, {0x22bab80, 0xc0127c7e30})
	external/org_golang_google_grpc/server.go:1211 +0xa8
github.com/kajirita2002/sns/go/services/user-stats/cmd/server.(*app).startGrpcServer.NewUnaryServerInterceptor.func3({0x278d7a8, 0xc0162fa5a0}, {0x22bab80, 0xc0127c7e30}, 0xc014c5b180, 0xc00db4b340)
	external/com_github_abema_abema_go_kit_v2/metric/grpcmetric/interceptor.go:19 +0x146
google.golang.org/grpc.getChainUnaryHandler.func1({0x278d7a8, 0xc0162fa5a0}, {0x22bab80, 0xc0127c7e30})
	external/org_golang_google_grpc/server.go:1211 +0xa8
github.com/kajirita2002/sns/go/services/user-stats/cmd/server.(*app).startGrpcServer.NewUnaryServerInterceptor.func2({0x278d7a8, 0xc0162fa5a0}, {0x22bab80, 0xc0127c7e30}, 0xc014c5b180?, 0xc00db4b300)
	go/pkg/middleware/trafficrouter/trafficrouter.go:39 +0x231
google.golang.org/grpc.NewServer.chainUnaryServerInterceptors.chainUnaryInterceptors.func1({0x278d7a8, 0xc0162fa5a0}, {0x22bab80, 0xc0127c7e30}, 0xc014c5b180, 0x78?)
	external/org_golang_google_grpc/server.go:1202 +0x7c
github.com/kajirita2002/sns/protogo/userstats/api._UserStats_ListEvents_Handler({0x2327a40, 0xc000c07620}, {0x278d7a8, 0xc0162fa5a0}, 0xc0162d8100, 0xc000c07580)
	external/com_github_abema_abema_backend_protogo/userstats/api/user_stats_grpc.pb.go:407 +0x143
google.golang.org/grpc.(*Server).processUnaryRPC(0xc000bf8400, {0x278d7a8, 0xc0162fa4b0}, {0x279a1a0, 0xc009cff520}, 0xc01624e360, 0xc004cb80f0, 0x3cdf560, 0x0)
	external/org_golang_google_grpc/server.go:1394 +0xe24
google.golang.org/grpc.(*Server).handleStream(0xc000bf8400, {0x279a1a0, 0xc009cff520}, 0xc01624e360)
	external/org_golang_google_grpc/server.go:1805 +0xe8a
google.golang.org/grpc.(*Server).serveStreams.func2.1()
	external/org_golang_google_grpc/server.go:1029 +0x7f
created by google.golang.org/grpc.(*Server).serveStreams.func2 in goroutine 1961
	external/org_golang_google_grpc/server.go:1040 +0x11d
`),
			want: `goroutine 27727477 [running]:
runtime/debug.Stack()
	GOROOT/src/runtime/debug/stack.go:26 +0x5e
github.com/redis/go-redis/extra/redisotel/v9.(*tracingHook).ProcessHook.func1({0x278d7a8, 0xc0162fa6c0}, {0x279cf08, 0xc015a73dc0})
	external/com_github_redis_go_redis_extra_redisotel_v9/tracing.go:130 +0x879
github.com/kajirita2002/sns/go/pkg/metric/redismetric/v9.(*MetricsHook).ProcessHook.func1({0x278d7a8?, 0xc0162fa6c0?}, {0x279cf08, 0xc015a73dc0})
	external/com_github_abema_abema_go_kit_v2/metric/redismetric/v9/hook.go:44 +0x38
github.com/redis/go-redis/v9.(*hooksMixin).processHook(...)
	external/com_github_redis_go_redis_v9/redis.go:190
github.com/redis/go-redis/v9.(*ClusterClient).Process(0xc012516cf8?, {0x278d7a8?, 0xc0162fa6c0?}, {0x279cf08, 0xc015a73dc0})
	external/com_github_redis_go_redis_v9/osscluster.go:939 +0x38
github.com/redis/go-redis/v9.cmdable.HMGet(...)
	external/com_github_redis_go_redis_v9/hash_commands.go:105
github.com/kajirita2002/sns/go/services/user-stats/repository/redis.(*Client).BatchGetEvents(0xc004c9fe30, {0x278d7a8, 0xc0162fa6c0}, {0xc0131ca3d0, 0xe}, {0x3d27040, 0x0, 0x0})
	go/services/user-stats/repository/redis/event.go:70 +0x9d6
github.com/kajirita2002/sns/go/services/user-stats/usecase.(*UsecaseImpl).ListEvents(0xc000d22c40, {0x278d7a8, 0xc0162fa6c0}, 0xc00db4b380)
	go/services/user-stats/usecase/event.go:131 +0x1f5
github.com/kajirita2002/sns/go/services/user-stats/gateway/grpc.(*Service).ListEvents(0xc000c07620, {0x278d7a8, 0xc0162fa6c0}, 0xc0127c7e30)
	go/services/user-stats/gateway/grpc/event.go:38 +0x185
github.com/kajirita2002/sns/protogo/userstats/api._UserStats_ListEvents_Handler.func1({0x278d7a8?, 0xc0162fa6c0?}, {0x22bab80?, 0xc0127c7e30?})
	external/com_github_abema_abema_backend_protogo/userstats/api/user_stats_grpc.pb.go:405 +0xcb
github.com/kajirita2002/sns/go/services/user-stats/cmd/server.(*app).startGrpcServer.(*app).newGrpcInterceptor.func4({0x278d7a8, 0xc0162fa5a0}, {0x22bab80, 0xc0127c7e30}, 0xc014c5b180, 0xc0142ce138)
	go/services/user-stats/cmd/server/grpc.go:96 +0x1b9
google.golang.org/grpc.getChainUnaryHandler.func1({0x278d7a8, 0xc0162fa5a0}, {0x22bab80, 0xc0127c7e30})
	external/org_golang_google_grpc/server.go:1211 +0xa8
github.com/kajirita2002/sns/go/services/user-stats/cmd/server.(*app).startGrpcServer.NewUnaryServerInterceptor.func3({0x278d7a8, 0xc0162fa5a0}, {0x22bab80, 0xc0127c7e30}, 0xc014c5b180, 0xc00db4b340)
	external/com_github_abema_abema_go_kit_v2/metric/grpcmetric/interceptor.go:19 +0x146
google.golang.org/grpc.getChainUnaryHandler.func1({0x278d7a8, 0xc0162fa5a0}, {0x22bab80, 0xc0127c7e30})
	external/org_golang_google_grpc/server.go:1211 +0xa8
github.com/kajirita2002/sns/go/services/user-stats/cmd/server.(*app).startGrpcServer.NewUnaryServerInterceptor.func2({0x278d7a8, 0xc0162fa5a0}, {0x22bab80, 0xc0127c7e30}, 0xc014c5b180?, 0xc00db4b300)
	go/pkg/middleware/trafficrouter/trafficrouter.go:39 +0x231
google.golang.org/grpc.NewServer.chainUnaryServerInterceptors.chainUnaryInterceptors.func1({0x278d7a8, 0xc0162fa5a0}, {0x22bab80, 0xc0127c7e30}, 0xc014c5b180, 0x78?)
	external/org_golang_google_grpc/server.go:1202 +0x7c
github.com/kajirita2002/sns/protogo/userstats/api._UserStats_ListEvents_Handler({0x2327a40, 0xc000c07620}, {0x278d7a8, 0xc0162fa5a0}, 0xc0162d8100, 0xc000c07580)
	external/com_github_abema_abema_backend_protogo/userstats/api/user_stats_grpc.pb.go:407 +0x143
google.golang.org/grpc.(*Server).processUnaryRPC(0xc000bf8400, {0x278d7a8, 0xc0162fa4b0}, {0x279a1a0, 0xc009cff520}, 0xc01624e360, 0xc004cb80f0, 0x3cdf560, 0x0)
	external/org_golang_google_grpc/server.go:1394 +0xe24
google.golang.org/grpc.(*Server).handleStream(0xc000bf8400, {0x279a1a0, 0xc009cff520}, 0xc01624e360)
	external/org_golang_google_grpc/server.go:1805 +0xe8a
google.golang.org/grpc.(*Server).serveStreams.func2.1()
	external/org_golang_google_grpc/server.go:1029 +0x7f
created by google.golang.org/grpc.(*Server).serveStreams.func2 in goroutine 1961
	external/org_golang_google_grpc/server.go:1040 +0x11d
`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dsp := newDDOtelSpanProcessor(nil)
			got := dsp.chopStack(tt.stack)
			assert.Equal(t, tt.want, got)
		})
	}
}

func getSpanAttributeByName(t *testing.T, spans tracetest.SpanStubs, name attribute.Key) attribute.Value {
	t.Helper()
	for _, span := range spans {
		for _, a := range span.Attributes {
			if a.Key == name {
				return a.Value
			}
		}
	}

	return attribute.Value{}
}
