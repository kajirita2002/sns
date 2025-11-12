package trace

import (
	"net/url"

	otelattribute "go.opentelemetry.io/otel/attribute"
	otelsemconv "go.opentelemetry.io/otel/semconv/v1.24.0"
)

const namespace = "sns"

type Attribute = otelattribute.KeyValue

func AttrBool(k string, v bool) Attribute {
	return otelattribute.Bool(namespacedKey(k), v)
}

func AttrInt(k string, v int) Attribute {
	return otelattribute.Int(namespacedKey(k), v)
}

func AttrIntSlice(k string, v []int) Attribute {
	return otelattribute.IntSlice(namespacedKey(k), v)
}

func AttrInt64(k string, v int64) Attribute {
	return otelattribute.Int64(namespacedKey(k), v)
}

func AttrInt64Slice(k string, v []int64) Attribute {
	return otelattribute.Int64Slice(namespacedKey(k), v)
}

func AttrFloat64(k string, v float64) Attribute {
	return otelattribute.Float64(namespacedKey(k), v)
}

func AttrString(k, v string) Attribute {
	return otelattribute.String(namespacedKey(k), v)
}

func AttrStringSlice(k string, v []string) Attribute {
	return otelattribute.StringSlice(namespacedKey(k), v)
}

func AttrFeatureFlagProviderName(v string) Attribute {
	return otelsemconv.FeatureFlagProviderName(v)
}

func AttrFeatureFlagKey(v string) Attribute {
	return otelsemconv.FeatureFlagKey(v)
}

func AttrFeatureFlagVariantBool(v bool) Attribute {
	return otelsemconv.FeatureFlagVariantKey.Bool(v)
}

func AttrFeatureFlagVariantString(v string) Attribute {
	return otelsemconv.FeatureFlagVariant(v)
}

func AttrFeatureFlagActor(v string) Attribute {
	return otelattribute.String("feature_flag.actor_id", v)
}

func AttrEndUserID(v string) Attribute {
	return otelsemconv.EnduserID(v)
}

func AttrHTTPRoute(v string) Attribute {
	return otelsemconv.HTTPRoute(v)
}

func AttrUserAgentOriginal(v string) Attribute {
	return otelsemconv.UserAgentOriginal(v)
}

func AttrRawString(k, v string) Attribute {
	return otelattribute.String(k, v)
}

func AttrRawBool(k string, v bool) Attribute {
	return otelattribute.Bool(k, v)
}

func AttrRequestTenancy(v string) Attribute {
	return otelattribute.String(namespacedKey("request.tenancy"), v)
}

// see https://opentelemetry.io/docs/specs/semconv/attributes-registry/url/
func AttrURL(u *url.URL) []Attribute {
	if u == nil || u.String() == "" {
		return []Attribute{}
	}
	return []Attribute{
		otelsemconv.URLFull(u.String()),
		otelsemconv.URLPath(u.Path),
		otelsemconv.URLQuery(u.RawQuery),
	}
}

type WorkloadTypeAttrValue string

const (
	WorkloadTypeAttrValueCronJob WorkloadTypeAttrValue = "cronjob"
	WorkloadTypeAttrValueJob     WorkloadTypeAttrValue = "job"
	WorkloadTypeAttrValueWorker  WorkloadTypeAttrValue = "worker"
)

func AttrWorkloadType(v WorkloadTypeAttrValue) Attribute {
	return otelattribute.String(namespacedKey("workload.type"), string(v))
}

// wrap a custom attribute key with the namespace.
func namespacedKey(k string) string {
	return namespace + k
}
