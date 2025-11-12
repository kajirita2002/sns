package featureflag

import (
	"context"
	"crypto/rand"
	"math/big"
	"sync/atomic"
	"time"

	"github.com/bucketeer-io/go-server-sdk/pkg/bucketeer"
	"github.com/bucketeer-io/go-server-sdk/pkg/bucketeer/user"

	"github.com/kajirita2002/sns/go/pkg/log"
	"github.com/kajirita2002/sns/go/pkg/trace"
	"github.com/kajirita2002/sns/protogo/baseconfig"
)

const (
	bucketeerFeatureTag = "backend"
	bucketeerProvider   = "bucketeer"
)

type BucketeerEvaluator struct {
	cli            bucketeer.SDK
	isReady        atomic.Bool
	gracefulPeriod time.Duration
	tracer         trace.Tracer
	logger         log.Logger
}

func newBucketeerEvaluator(ctx context.Context, cfg baseconfig.BucketeerConfig, tracer trace.Tracer, logger log.Logger) *BucketeerEvaluator {
	opts := []bucketeer.Option{
		bucketeer.WithHost(cfg.ApiHost),
		bucketeer.WithPort(int(cfg.ApiPort)),
		bucketeer.WithAPIKey(cfg.ApiKey),
		bucketeer.WithTag(bucketeerFeatureTag),
		bucketeer.WithEnableLocalEvaluation(cfg.EnableLocalEvaluation),
		bucketeer.WithCachePollingInterval(cfg.CachePollingInterval),
		bucketeer.WithEventQueueCapacity(int(cfg.EventQueueCapacity)),
		bucketeer.WithNumEventFlushWorkers(int(cfg.EventFlushWorkerNum)),
		bucketeer.WithEventFlushInterval(cfg.EventFlushInterval),
		bucketeer.WithEventFlushSize(int(cfg.EventFlushSize)),
		bucketeer.WithEnableDebugLog(false),
		// bucketeer.WithErrorLogger(o.errorLogger),
	}

	e := &BucketeerEvaluator{
		cli:            bucketeer.NewNopSDK(),
		gracefulPeriod: time.Second,
		tracer:         tracer,
		logger:         logger.NewChildWithName("featureflag-bucketeer"),
	}
	e.logger.Info(ctx, "Starting feature flag bucketeer evaluator...")

	// TODO: add log and return when i has exceeded a limit.
	go func() {
		i := 0
		baseDelay := 100 * time.Millisecond //nolint:mnd
		for {
			select {
			case <-ctx.Done():
				return
			default:
				cli, err := bucketeer.NewSDK(ctx, opts...)
				if err == nil {
					e.cli = cli
					e.isReady.Store(true)
					e.logger.Info(ctx, "Feature flag bucketeer evaluator is ready")
					return
				}

				e.logger.Error(ctx, "Failed to create feature flag bucketeer client, retrying...", log.Error(err))
				// exponential backoff
				delay := baseDelay * (1 << i)
				n, _ := rand.Int(rand.Reader, big.NewInt(int64(delay)))
				jitter := time.Duration(n.Int64())
				time.Sleep(delay + jitter)
				i++
			}
		}
	}()

	return e
}

func (e *BucketeerEvaluator) Close() {
	if !e.isReady.Load() {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), e.gracefulPeriod)
	defer cancel()

	if err := e.cli.Close(ctx); err != nil {
		e.logger.Error(ctx, "Failed to close feature flag bucketeer client", log.Error(err))
	}
}

func (e *BucketeerEvaluator) Name() EvaluatorName {
	return EvaluationNameBucketeer
}

func (e *BucketeerEvaluator) BoolWithDetails(ctx context.Context, a Actor, f Feature[bool]) Result[bool] {
	span, isValidSpan := trace.SpanFromContext(ctx)

	if !e.isReady.Load() {
		if isValidSpan {
			span.SetAttributes(
				trace.AttrString("feature_flag.user_id", a.ID),
				trace.AttrFeatureFlagProviderName(bucketeerProvider),
				trace.AttrFeatureFlagKey(f.ID),
				trace.AttrFeatureFlagVariantBool(f.DefaultValue),
			)
		}
		return Result[bool]{
			FeatureID:         f.ID,
			EvaluatorName:     EvaluationNameBucketeer,
			Actor:             a,
			VariationValue:    f.DefaultValue,
			Reason:            ReasonDefault,
			ReasonDescription: "bucketeer client is not ready",
		}
	}

	u := user.NewUser(a.ID, a.Metadata)
	r := e.cli.BoolVariationDetails(ctx, u, f.ID, f.DefaultValue)

	if isValidSpan {
		span.SetAttributes(
			trace.AttrString("feature_flag.user_id", a.ID),
			trace.AttrFeatureFlagProviderName(bucketeerProvider),
			trace.AttrFeatureFlagKey(r.FeatureID),
			trace.AttrFeatureFlagVariantBool(r.VariationValue),
		)
	}
	return Result[bool]{
		FeatureID:         f.ID,
		FeatureVersion:    r.FeatureVersion,
		EvaluatorName:     EvaluationNameBucketeer,
		Actor:             a,
		VariationValue:    r.VariationValue,
		VariationID:       r.VariationID,
		VariationName:     r.VariationName,
		Reason:            Reason(r.Reason),
		ReasonDescription: "evaluated by bucketeer",
	}
}

func (e *BucketeerEvaluator) Bool(ctx context.Context, a Actor, f Feature[bool]) bool {
	return e.BoolWithDetails(ctx, a, f).VariationValue
}

func (e *BucketeerEvaluator) StringWithDetails(ctx context.Context, a Actor, f Feature[string]) Result[string] {
	span, isValidSpan := trace.SpanFromContext(ctx)

	if !e.isReady.Load() {
		if isValidSpan {
			span.SetAttributes(
				trace.AttrString("feature_flag.user_id", a.ID),
				trace.AttrFeatureFlagProviderName(bucketeerProvider),
				trace.AttrFeatureFlagKey(f.ID),
				trace.AttrFeatureFlagVariantString(f.DefaultValue),
			)
		}
		return Result[string]{
			FeatureID:         f.ID,
			EvaluatorName:     EvaluationNameBucketeer,
			Actor:             a,
			VariationValue:    f.DefaultValue,
			Reason:            ReasonDefault,
			ReasonDescription: "bucketeer client is not ready",
		}
	}

	u := user.NewUser(a.ID, a.Metadata)
	r := e.cli.StringVariationDetails(ctx, u, f.ID, f.DefaultValue)

	if isValidSpan {
		span.SetAttributes(
			trace.AttrString("feature_flag.user_id", a.ID),
			trace.AttrFeatureFlagProviderName(bucketeerProvider),
			trace.AttrFeatureFlagKey(r.FeatureID),
			trace.AttrFeatureFlagVariantString(r.VariationValue),
		)
	}
	return Result[string]{
		FeatureID:         f.ID,
		FeatureVersion:    r.FeatureVersion,
		EvaluatorName:     EvaluationNameBucketeer,
		Actor:             a,
		VariationValue:    r.VariationValue,
		VariationID:       r.VariationID,
		VariationName:     r.VariationName,
		Reason:            Reason(r.Reason),
		ReasonDescription: "evaluated by bucketeer",
	}
}

func (e *BucketeerEvaluator) String(ctx context.Context, a Actor, f Feature[string]) string {
	return e.StringWithDetails(ctx, a, f).VariationValue
}

// TODO: Ask bucketeer team to update the SDK to have list method to reduce calls to the SDK.
func (e *BucketeerEvaluator) Snapshot(ctx context.Context, a Actor, fs FeatureList) Snapshot {
	if !e.isReady.Load() {
		return NewSnapshot(a, nil, nil)
	}

	bools := make([]Result[bool], 0, len(fs.BoolFeatures))
	for _, f := range fs.BoolFeatures {
		r := e.BoolWithDetails(ctx, a, f)
		bools = append(bools, r)
	}

	strings := make([]Result[string], 0, len(fs.StringFeatures))
	for _, f := range fs.StringFeatures {
		r := e.StringWithDetails(ctx, a, f)
		strings = append(strings, r)
	}

	return NewSnapshot(a, bools, strings)
}

// TODO: Enable metrics
var _ Evaluator = (*BucketeerEvaluator)(nil)
