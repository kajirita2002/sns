package featureflagid

import "github.com/kajirita2002/sns/go/pkg/featureflag"

//nolint:gochecknoglobals
var (
	EnableNoExpiryMode = featureflag.Feature[bool]{
		ID:           "backend-jwt-enable-no-expiry-mode",
		DefaultValue: true,
	}
	EnableGatewayCountryRestriction = featureflag.Feature[bool]{
		ID:           "backend-gateway-enable-country-restriction",
		DefaultValue: false,
	}
)
