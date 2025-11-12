package authorization

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"

	"github.com/kajirita2002/sns/go/pkg/jwt"
	mock_jwt "github.com/kajirita2002/sns/go/pkg/jwt/mock"
	"github.com/kajirita2002/sns/go/pkg/log"
)

func TestMiddleware_Authenticate(t *testing.T) {
	t.Parallel()

	dummyHandler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	assertHandler := func(t *testing.T, expect jwt.Claims, h http.Handler) http.Handler {
		t.Helper()
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u := jwt.FromContext(r.Context())
			assert.Equal(t, expect, u)
			h.ServeHTTP(w, r)
		})
	}

	type params struct {
		googleBotToken string
		serviceToken   string
	}
	tests := []struct {
		name     string
		injector func(*mock_jwt.MockParser)
		params   params
		token    string
		out      jwt.Claims
	}{
		{
			name: "success with user context",
			injector: func(m *mock_jwt.MockParser) {
				expect := jwt.Claims{UserID: "user001", DeviceID: "device001"}
				m.EXPECT().Parse(gomock.Any(), "dummy").Return(expect, nil)
			},
			params: params{},
			token:  "dummy",
			out:    jwt.Claims{UserID: "user001", DeviceID: "device001"},
		},
		{
			name:     "success with google bot",
			injector: func(_ *mock_jwt.MockParser) {},
			params:   params{googleBotToken: "googleBotToken"},
			token:    "googleBotToken",
			out:      jwt.Claims{UserID: GooglebotUserID, DeviceID: BotDeviceID},
		},
		{
			name:     "success with service account",
			injector: func(_ *mock_jwt.MockParser) {},
			params:   params{serviceToken: "serviceToken"},
			token:    "serviceToken",
			out:      jwt.Claims{UserID: ServiceUserID, DeviceID: BotDeviceID},
		},
		{
			name:     "empty claims when no token",
			injector: func(_ *mock_jwt.MockParser) {},
			params:   params{},
			token:    "",
			out:      jwt.Claims{},
		},
		{
			name: "empty claims when invalid token",
			injector: func(m *mock_jwt.MockParser) {
				m.EXPECT().Parse(gomock.Any(), "invalid").Return(jwt.Claims{}, errors.New("err"))
			},
			params: params{},
			token:  "invalid",
			out:    jwt.Claims{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			m := mock_jwt.NewMockParser(ctrl)
			tt.injector(m)
			am := NewMiddleware([]jwt.Parser{m}, nil, tt.params.googleBotToken, tt.params.serviceToken, log.NewNoopLogger())

			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", tt.token)) //nolint:perfsprint

			am.Authenticate(assertHandler(t, tt.out, dummyHandler)).ServeHTTP(w, req)
		})
	}
}

func TestMiddleware_Authorize(t *testing.T) {
	t.Parallel()

	dummyHandler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	tests := []struct {
		name         string
		wl           map[string]struct{}
		authenticate func(h http.Handler) http.Handler
		out          int
	}{
		{
			name: "authenticated",
			wl:   nil,
			authenticate: func(h http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					claims := jwt.Claims{UserID: "user001", DeviceID: "device001"}
					h.ServeHTTP(w, r.WithContext(jwt.WithUser(r.Context(), claims)))
				})
			},
			out: http.StatusOK,
		},
		{
			name: "white list",
			wl: map[string]struct{}{
				"/": {},
			},
			authenticate: func(h http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					h.ServeHTTP(w, r)
				})
			},
			out: http.StatusOK,
		},
		{
			name: "fail",
			wl:   nil,
			authenticate: func(h http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					h.ServeHTTP(w, r)
				})
			},
			out: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			am := NewMiddleware(nil, tt.wl, "", "", log.NewNoopLogger())

			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/", nil)

			tt.authenticate(am.Authorize(dummyHandler)).ServeHTTP(w, req)
			assert.Equal(t, tt.out, w.Code)
		})
	}
}

func TestMiddleware_getBearerTokenFromAuthHeader(t *testing.T) {
	t.Parallel()
	type args struct {
		r func() *http.Request
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr error
	}{
		{
			name: "success",
			args: args{
				r: func() *http.Request {
					r := httptest.NewRequest(http.MethodGet, "/", nil)
					r.Header.Set("Authorization", "Bearer dummy")
					return r
				},
			},
			want:    "dummy",
			wantErr: nil,
		},
		{
			name: "fail with no token",
			args: args{
				r: func() *http.Request {
					r := httptest.NewRequest(http.MethodGet, "/", nil)
					r.Header.Set("Authorization", "")
					return r
				},
			},
			want:    "",
			wantErr: nil,
		},
		{
			name: "fail with invalid token",
			args: args{
				r: func() *http.Request {
					r := httptest.NewRequest(http.MethodGet, "/", nil)
					r.Header.Set("Authorization", "dummy")
					return r
				},
			},
			want:    "",
			wantErr: errInvalidAuthorizationHeader,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			a := &Middleware{}
			got, err := a.getBearerTokenFromAuthHeader(tt.args.r())
			assert.Equal(t, tt.want, got)
			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}
