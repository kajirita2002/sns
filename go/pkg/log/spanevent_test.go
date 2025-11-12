package log

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	otelattribute "go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	oteltrace "go.opentelemetry.io/otel/trace"
)

type dummySpan struct {
	oteltrace.Span
	recordedEvents []string
	recordedErrors []error
	attributes     []otelattribute.KeyValue
	isRecording    bool
}

func (d *dummySpan) IsRecording() bool { return d.isRecording }

func (d *dummySpan) AddEvent(name string, options ...oteltrace.EventOption) {
	if !d.isRecording {
		return
	}
	d.recordedEvents = append(d.recordedEvents, name)
	config := oteltrace.NewEventConfig(options...)
	d.attributes = append(d.attributes, config.Attributes()...)
}

func (d *dummySpan) RecordError(err error, options ...oteltrace.EventOption) {
	if !d.isRecording {
		return
	}
	d.recordedErrors = append(d.recordedErrors, err)
	config := oteltrace.NewEventConfig(options...)
	d.attributes = append(d.attributes, config.Attributes()...)
}

func (d *dummySpan) SetStatus(_ codes.Code, _ string) {}

func Test_addSpanEvent(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name       string
		fields     []Field
		msg        string
		setupSpan  func(t *testing.T) (context.Context, *dummySpan) // Spanのセットアップ関数
		assertFunc func(t *testing.T, span *dummySpan, tc testCase) // アサーション関数
		// wantEvent, wantAttrs, wantErr は assertFunc 内で利用
		wantEvent bool                     // アサーション関数内で利用
		wantAttrs []otelattribute.KeyValue // アサーション関数内で利用
		wantErr   error                    // アサーション関数内で利用
	}

	testErr := errors.New("err")

	tests := []testCase{
		{
			name:   "Does nothing if span does not exist",
			fields: nil,
			msg:    "msg",
			setupSpan: func(t *testing.T) (context.Context, *dummySpan) {
				t.Helper()
				return context.Background(), nil // Span を nil で返す
			},
			assertFunc: func(t *testing.T, span *dummySpan, _ testCase) {
				t.Helper()
				assert.Nil(t, span, "Span should be nil") // Spanがnilであることを確認
			},
			wantEvent: false,
			wantAttrs: nil,
			wantErr:   nil,
		},
		{
			name:   "Correctly converts each FieldType to attributes",
			fields: []Field{String("str", "abc"), Int("i", 1), Int64("i64", 2), Float64("f", 3.14), Bool("b", true)},
			msg:    "test",
			setupSpan: func(t *testing.T) (context.Context, *dummySpan) {
				t.Helper()
				span := &dummySpan{isRecording: true}
				ctx := oteltrace.ContextWithSpan(context.Background(), span)
				return ctx, span
			},
			assertFunc: func(t *testing.T, span *dummySpan, tc testCase) {
				t.Helper()
				assert.NotNil(t, span)
				assert.True(t, span.isRecording, "Span should be recording")
				assert.Len(t, span.recordedEvents, 1, "Event was not recorded")
				assert.Equal(t, tc.msg, span.recordedEvents[0])
				if assert.NotNil(t, span.attributes) {
					assert.ElementsMatch(t, tc.wantAttrs, span.attributes, "Recorded attributes do not match expected")
				}
				assert.Empty(t, span.recordedErrors, "No error should be recorded")
			},
			wantEvent: true, // assertFunc 内で利用
			wantAttrs: []otelattribute.KeyValue{ // assertFunc 内で利用
				otelattribute.String("str", "abc"),
				otelattribute.Int("i", 1),
				otelattribute.Int64("i64", 2),
				otelattribute.Float64("f", 3.14),
				otelattribute.Bool("b", true),
			},
			wantErr: nil, // assertFunc 内で利用
		},
		{
			name:   "RecordError is called for error type",
			fields: []Field{Error(testErr)},
			msg:    "errormsg",
			setupSpan: func(t *testing.T) (context.Context, *dummySpan) {
				t.Helper()
				span := &dummySpan{isRecording: true}
				ctx := oteltrace.ContextWithSpan(context.Background(), span)
				return ctx, span
			},
			assertFunc: func(t *testing.T, span *dummySpan, tc testCase) {
				t.Helper()
				assert.NotNil(t, span)
				assert.True(t, span.isRecording, "Span should be recording")
				assert.Len(t, span.recordedErrors, 1, "RecordError was not called")
				assert.Equal(t, tc.wantErr, span.recordedErrors[0])
				assert.Condition(t, func() bool { return span.attributes == nil || len(span.attributes) == 0 }, "Attributes should be nil or empty for RecordError without options")
				assert.Empty(t, span.recordedEvents, "No event should be recorded")
			},
			wantEvent: false,
			wantAttrs: []otelattribute.KeyValue{},
			wantErr:   testErr, // errors.New // fmt.Errorf("errormsg: %w", testErr),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx, span := tc.setupSpan(t)            // 各テストケースのセットアップを実行
			addSpanEvent(ctx, tc.msg, tc.fields...) // Call the function under test
			tc.assertFunc(t, span, tc)              // 各テストケースのアサーションを実行
		})
	}
}
