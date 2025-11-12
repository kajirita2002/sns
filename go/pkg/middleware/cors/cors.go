package cors

import (
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type OriginValidationRule interface {
	Match(u *url.URL) bool
}

type Domain struct {
	Domain           string `yaml:"domain"`
	IncludeSubdomain bool   `yaml:"includeSubdomain"`
	AllowInsecure    bool   `yaml:"allowInsecure"` // if false, allow https scheme only
}

func (d Domain) Match(u *url.URL) bool {
	if !d.AllowInsecure && u.Scheme != "https" {
		return false
	}
	hostname := u.Hostname()
	return d.Domain == hostname ||
		d.IncludeSubdomain && strings.HasSuffix(hostname, "."+d.Domain)
}

type Loopback struct{}

func (l Loopback) Match(u *url.URL) bool {
	hostname := u.Hostname()
	if net.ParseIP(hostname).IsLoopback() || hostname == "localhost" {
		return true
	}
	return false
}

func isValidOrigin(origin string, rules []OriginValidationRule) bool {
	if origin == "" {
		return false
	}

	u, err := url.Parse(origin)
	if err != nil {
		return false
	}

	for _, r := range rules {
		if r.Match(u) {
			return true
		}
	}

	return false
}

type Option interface {
	apply(opt *option)
}

type option struct {
	allowHeaders    []string
	allowCredential bool
}

func WithAllowHeaders(headers []string) Option {
	hs := make([]string, len(headers))
	for i, h := range headers {
		hs[i] = http.CanonicalHeaderKey(h)
	}
	return allowHeaders(hs)
}

type allowHeaders []string

func (a allowHeaders) apply(o *option) {
	o.allowHeaders = append(o.allowHeaders, a...)
}

func WithAllowCredential() Option {
	return allowCredentialOption(true)
}

type allowCredentialOption bool

func (u allowCredentialOption) apply(o *option) {
	o.allowCredential = bool(u)
}

func Middleware(rules []OriginValidationRule, opts ...Option) func(http.Handler) http.Handler {
	opt := option{
		allowHeaders: []string{
			"Accept", "Accept-Encoding", "Content-Type", "Authorization", "If-Modified-Since", "If-None-Match",
		},
		allowCredential: false,
	}
	for _, o := range opts {
		o.apply(&opt)
	}

	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := w.Header()
			// Always set Vary header.
			// Do not set `Access-Control-Request-Method` and `Access-Control-Request-Headers` because Cloud CDN is not supported its values.
			// see: https://cloud.google.com/cdn/docs/caching#non-cacheable_content
			vary := header.Get("Vary")
			if vary != "" {
				vary += ",Origin"
			} else {
				vary = "Origin"
			}
			header.Set("Vary", vary)

			origin := r.Header.Get("Origin")
			if !isValidOrigin(origin, rules) {
				if r.Method == http.MethodOptions {
					w.WriteHeader(http.StatusForbidden)
					return
				}

				h.ServeHTTP(w, r)
				return
			}

			if opt.allowCredential {
				header.Set("Access-Control-Allow-Credentials", "true")
			}
			header.Set("Access-Control-Allow-Origin", origin)
			if r.Method == http.MethodOptions {
				header.Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
				header.Set("Access-Control-Allow-Headers", strings.Join(opt.allowHeaders, ", "))
				header.Set("Access-Control-Max-Age", "86400")
				w.WriteHeader(http.StatusNoContent)
				return // do not pass preflight request to next handler
			}
			h.ServeHTTP(w, r)
		})
	}
}

func NewRules(path string) ([]OriginValidationRule, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	domains := make([]Domain, 0)
	if err := yaml.Unmarshal(b, &domains); err != nil {
		return nil, err
	}
	cfg := make([]OriginValidationRule, 0, len(domains))
	for i := range domains {
		cfg = append(cfg, domains[i])
	}
	return cfg, nil
}
