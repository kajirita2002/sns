package trafficrouter

import (
	"context"
	"net/http"
	"os"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

const (
	// ShadowHeader は istio のルーティングを制御するためのヘッダーです。
	// NOTE:
	//	ShadowHeader が指定されている場合は、 istio はその値を使って VirtualService によるルーティングを行います。
	// 	このヘッダーはユーザーから指定されることはなく、 ABEMA 開発者によって動作確認や負荷試験などの目的のために指定されます。
	ShadowHeader = "X-Request-Tenancy"
	// ShadowHeaderEnvVar は環境変数名で、ShadowHeader の値を取得するために使用されます。
	ShadowHeaderEnvVar = "ABM_REQUEST_TENANCY"
)

// NewHTTPMiddleware はヘッダーの内容をマイクロサービスに伝播させるためにシャドーヘッダーを取得し、metadata に追加します。
func NewHTTPMiddleware(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		shadowHeader := GetShadowHeader(r)
		if shadowHeader == "" {
			h.ServeHTTP(w, r)
			return
		}

		ctx := metadata.AppendToOutgoingContext(r.Context(), strings.ToLower(ShadowHeader), shadowHeader)
		h.ServeHTTP(w, r.WithContext(ctx))
	})
}

// NewUnaryServerInterceptor は context の内容をマイクロサービスに伝播させるためにシャドーヘッダーを取得し、metadata に追加します。
func NewUnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		shadowHeader := GetShadowHeaderFromContext(ctx)
		if shadowHeader == "" {
			return handler(ctx, req)
		}

		ctx = addShadowHeaderToOutgoingContext(ctx, shadowHeader)
		return handler(ctx, req)
	}
}

func GetShadowHeader(r *http.Request) string {
	return r.Header.Get(ShadowHeader)
}

// GetShadowHeaderFromContext は context からシャドーヘッダーを取得します。
// NOTE: このメソッドが呼び出されるのは gateway や microservice など様々です。そのため、outgoing context と incoming context の両方を考慮した実装にしなければなりません。
func GetShadowHeaderFromContext(ctx context.Context) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		md, ok = metadata.FromOutgoingContext(ctx)
		if !ok {
			return ""
		}
	}

	destination, ok := md[strings.ToLower(ShadowHeader)]
	if !ok {
		return ""
	}
	return destination[0]
}

// transport は http.RoundTripper をラップして、リクエストにシャドーヘッダーを追加する役割を持ちます。
type transport struct {
	origin http.RoundTripper
}

// RoundTrip はリクエストにシャドーヘッダーを追加し、元の RoundTrip を呼び出します。
func (t *transport) RoundTrip(req *http.Request) (*http.Response, error) {
	header := GetShadowHeaderFromContext(req.Context())
	if header != "" {
		req.Header.Set(ShadowHeader, header)
	}

	return t.origin.RoundTrip(req)
}

// NewHTTPTransport は http.RoundTripper をラップした transport を返します。
func NewHTTPTransport(origin http.RoundTripper) http.RoundTripper {
	return &transport{origin: origin}
}

// addShadowHeaderToOutgoingContext はシャドーヘッダーをOutgoingContextに設定します。
// すでに同じキーが設定されている場合は、既存の設定を優先します。
func addShadowHeaderToOutgoingContext(ctx context.Context, shadowHeader string) context.Context {
	if shadowHeader == "" {
		return ctx
	}

	md, ok := metadata.FromOutgoingContext(ctx)
	if ok {
		if _, exists := md[strings.ToLower(ShadowHeader)]; exists {
			return ctx // 既存の設定を優先
		}
		// 既存のmetadataに追加
		return metadata.AppendToOutgoingContext(ctx, strings.ToLower(ShadowHeader), shadowHeader)
	}

	// OutgoingContextが存在しない場合は新規作成
	md = metadata.New(map[string]string{strings.ToLower(ShadowHeader): shadowHeader})
	return metadata.NewOutgoingContext(ctx, md)
}

// SetShadowHeaderToOutgoingContext は環境変数からシャドーヘッダーを取得し、OutgoingContextに設定します。
// ただし、すでにOutgoingContextに同じキーが設定されている場合は、既存の設定を優先します。
func SetShadowHeaderToOutgoingContext(ctx context.Context) context.Context {
	// 環境変数からシャドーヘッダーを取得
	shadowHeader := os.Getenv(ShadowHeaderEnvVar)
	return addShadowHeaderToOutgoingContext(ctx, shadowHeader)
}
