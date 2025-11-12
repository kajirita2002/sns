package authorization

import (
	"errors"
	"net/http"
	"strings"

	"github.com/kajirita2002/sns/go/pkg/jwt"
	"github.com/kajirita2002/sns/go/pkg/log"
)

var errInvalidAuthorizationHeader = errors.New("authorization header format must be Bearer {token}")

const (
	// GooglebotUserID for google bot requests.
	GooglebotUserID = "googlebot"
	ServiceUserID   = "--------------"
	BotDeviceID     = "00000000-0000-0000-0000-000000000000"
)

type Middleware struct {
	multiParser    jwt.Parser
	whiteListPaths map[string]struct{}
	googleBotToken string
	serviceToken   string
	logger         log.Logger
}

func NewMiddleware(
	parsers []jwt.Parser,
	whiteListPaths map[string]struct{},
	googleBotToken string,
	serviceToken string,
	logger log.Logger,
) *Middleware {
	return &Middleware{
		multiParser:    jwt.NewMultiParser(parsers...),
		whiteListPaths: whiteListPaths,
		googleBotToken: googleBotToken,
		serviceToken:   serviceToken,
		logger:         logger,
	}
}

// Authenticate authenticate a user from JWT contained in HTTP headers.
// This middleware only adds claims to context if a user has valid JWT.
func (m *Middleware) Authenticate(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, err := m.getBearerTokenFromAuthHeader(r)
		if err != nil {
			m.logger.Warn(r.Context(), "auth: failed to extract authorization header", log.Error(err))
			h.ServeHTTP(w, r)
			return
		}
		ctx := r.Context()
		switch token {
		case "":
			h.ServeHTTP(w, r)
			return
		case m.googleBotToken:
			ctx = jwt.WithUser(ctx, jwt.Claims{
				UserID:   GooglebotUserID,
				DeviceID: BotDeviceID,
			})
			h.ServeHTTP(w, r.WithContext(ctx))
			return
		case m.serviceToken:
			ctx = jwt.WithUser(ctx, jwt.Claims{
				UserID:   ServiceUserID,
				DeviceID: BotDeviceID,
			})
			h.ServeHTTP(w, r.WithContext(ctx))
			return
		}

		claims, err := m.multiParser.Parse(ctx, token)
		if err != nil {
			m.logger.Warn(r.Context(), "auth: failed to parse access token", log.Error(err))
			h.ServeHTTP(w, r)
			return
		}

		h.ServeHTTP(w, r.WithContext(jwt.WithUser(ctx, claims)))
	})
}

// Authorize allows that a user can use next handler only if he meets some conditions.
func (m *Middleware) Authorize(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := m.whiteListPaths[r.URL.Path]; ok {
			h.ServeHTTP(w, r)
			return
		}

		u := jwt.FromContext(r.Context())
		if u.Authenticated() {
			h.ServeHTTP(w, r)
			return
		}

		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
	})
}

// getBearerTokenFromAuthHeader is a "TokenExtractor" that takes a give request and extracts
// the JWT token from the Authorization header.
func (m *Middleware) getBearerTokenFromAuthHeader(r *http.Request) (string, error) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return "", nil // No error, just no token
	}

	authHeaderParts := strings.SplitN(authHeader, " ", 2) //nolint:mnd
	if len(authHeaderParts) != 2 || !strings.EqualFold(authHeaderParts[0], "bearer") {
		return "", errInvalidAuthorizationHeader
	}

	return authHeaderParts[1], nil
}
