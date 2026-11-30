// This file is hand-written and protected by .fernignore. Fern will not
// regenerate or overwrite it. The companion generated client lives in
// client.go (DO NOT EDIT).

package client

import (
	"context"
	"net/http"
	"os"

	api "github.com/islo-labs/go-sdk"
	"github.com/islo-labs/go-sdk/core"
	"github.com/islo-labs/go-sdk/customauth"
	"github.com/islo-labs/go-sdk/internal"
	"github.com/islo-labs/go-sdk/option"
)

// Default base URL and environment variable names for NewIslo.
const (
	envIsloAPIKey     = "ISLO_API_KEY"
	envIsloBaseURL    = "ISLO_BASE_URL"
	envIsloComputeURL = "ISLO_COMPUTE_URL"
	defaultControlURL = "https://api.islo.dev"
	defaultComputeURL = "https://ca.compute.islo.dev"
)

// NewIslo exchanges WithAPIKey (or ISLO_API_KEY) for a cached session token.
// WithAPIKeyFunc retains the generated client's direct bearer-token semantics.
// Explicit BaseURL overrides the environment's control URL. Explicit environment
// URLs override ISLO_BASE_URL/ISLO_COMPUTE_URL, then production defaults apply.
// All generated options are forwarded, including retry and streaming settings.
func NewIslo(opts ...option.RequestOption) *Client {
	options := core.NewRequestOptions(opts...)
	controlURL := firstURL(options.BaseURL,
		internal.ResolveEnvironmentBaseURL(options.Environment, "Control"),
		os.Getenv(envIsloBaseURL), defaultControlURL)
	computeURL := firstURL(internal.ResolveEnvironmentBaseURL(options.Environment, "Compute"),
		os.Getenv(envIsloComputeURL), defaultComputeURL)
	base := options.HTTPClient
	authBase := base
	if hc, ok := base.(*http.Client); base == nil || (ok && hc == nil) {
		base = http.DefaultClient
		authBase = nil
	}
	token := options.APIKeyFunc
	var sessionToken func(context.Context) (string, error)
	if options.APIKey == "" && token != nil {
		sessionToken = func(_ context.Context) (string, error) { return token() }
	} else {
		apiKey := options.APIKey
		if apiKey == "" {
			apiKey = os.Getenv(envIsloAPIKey)
		}
		provider := customauth.NewProvider(controlURL, apiKey, 0, authBase)
		sessionToken = provider.Token
	}
	forwarded := append([]option.RequestOption{}, opts...)
	// A global BaseURL would route compute calls to control. Resolve it into
	// the control environment field and let each generated endpoint pick its plane.
	forwarded = append(forwarded,
		// Token evaluation belongs to sessionHTTPClient, once per attempt.
		option.WithAPIKeyFunc(nil),
		option.WithBaseURL(""),
		option.WithEnvironment(api.Environment{Control: controlURL, Compute: computeURL}),
		option.WithHTTPClient(&sessionHTTPClient{base: base, token: sessionToken}),
	)
	return NewClient(forwarded...)
}

func firstURL(candidates ...string) string {
	for _, candidate := range candidates {
		if candidate != "" {
			return candidate
		}
	}
	return ""
}

type sessionHTTPClient struct {
	base  core.HTTPClient
	token func(context.Context) (string, error)
}

func (c *sessionHTTPClient) Do(req *http.Request) (*http.Response, error) {
	token, err := c.token(req.Context())
	if err != nil {
		return nil, err
	}
	cloned := req.Clone(req.Context())
	cloned.Header.Set("Authorization", "Bearer "+token)
	return c.base.Do(cloned)
}
