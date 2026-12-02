// This file is hand-written and protected by .fernignore. Fern will not
// regenerate or overwrite it. The companion generated client lives in
// client.go (DO NOT EDIT). Its private newClient initializer populates resources;
// the public Client type and NewClient/NewIslo constructor names stay unchanged.

package client

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"

	api "github.com/islo-labs/go-sdk"
	"github.com/islo-labs/go-sdk/core"
	"github.com/islo-labs/go-sdk/customauth"
	"github.com/islo-labs/go-sdk/internal"
	"github.com/islo-labs/go-sdk/option"
)

// Default base URL and environment variable names for NewIslo.
const (
	envIsloAPIKey       = "ISLO_API_KEY"
	envIsloBaseURL      = "ISLO_BASE_URL"
	envIsloComputeURL   = "ISLO_COMPUTE_URL"
	defaultControlURL   = "https://api.islo.dev"
	computeDiscoveryURL = "https://compute.invalid"
)

// NewIslo exchanges WithAPIKey (or ISLO_API_KEY) for a cached session token.
// WithAPIKeyFunc retains the generated client's direct bearer-token semantics.
// Explicit BaseURL overrides the environment's control URL. Compute routing uses
// only ISLO_COMPUTE_URL or the tenant's default region, ignoring Environment.Compute.
// All generated options are forwarded, including retry and streaming settings.
func NewIslo(opts ...option.RequestOption) *Client {
	return newClientWithComputeDiscovery(true, opts...)
}

// NewClient uses a session JWT from WithAPIKey, WithAPIKeyFunc or ISLO_API_KEY
// directly, without access-key exchange. Compute routing uses only
// ISLO_COMPUTE_URL or discovery of the tenant's default region, as in NewIslo.
func NewClient(opts ...option.RequestOption) *Client {
	return newClientWithComputeDiscovery(false, opts...)
}

func newClientWithComputeDiscovery(exchangeKey bool, opts ...option.RequestOption) *Client {
	options := core.NewRequestOptions(opts...)
	controlURL := firstURL(options.BaseURL,
		internal.ResolveEnvironmentBaseURL(options.Environment, "Control"),
		os.Getenv(envIsloBaseURL), defaultControlURL)
	computeURL := firstURL(os.Getenv(envIsloComputeURL), computeDiscoveryURL)
	base := options.HTTPClient
	authBase := base
	if hc, ok := base.(*http.Client); base == nil || (ok && hc == nil) {
		base = http.DefaultClient
		authBase = nil
	}
	var sessionToken func(context.Context) (string, error)
	if exchangeKey {
		token := options.APIKeyFunc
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
	}
	transport := &sessionHTTPClient{base: base, token: sessionToken}
	forwarded := append([]option.RequestOption{}, opts...)
	// A global BaseURL would route compute calls to control. Resolve it into
	// the control environment field and let each generated endpoint pick its plane.
	forwarded = append(forwarded,
		option.WithBaseURL(""),
		option.WithEnvironment(api.Environment{Control: controlURL, Compute: computeURL}),
		option.WithHTTPClient(transport),
	)
	if exchangeKey {
		// Token evaluation belongs to sessionHTTPClient, once per attempt.
		forwarded = append(forwarded, option.WithAPIKeyFunc(nil))
	}
	client := newClient(forwarded...)
	transport.discover = func(ctx context.Context) (string, error) {
		regions, err := client.Tenants.ListTenantComputeRegions(ctx)
		if err != nil {
			return "", fmt.Errorf("discover compute URL: %w", err)
		}
		for _, region := range regions.Items {
			if region != nil && region.IsDefault != nil && *region.IsDefault {
				parsed, err := url.Parse(region.ApiUrl)
				if err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != "" && parsed.Hostname() != "compute.invalid" {
					return strings.TrimRight(region.ApiUrl, "/"), nil
				}
				break
			}
		}
		return "", fmt.Errorf("GET /tenants/regions did not return a default region with a usable api_url")
	}
	return client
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
	base       core.HTTPClient
	token      func(context.Context) (string, error)
	discover   func(context.Context) (string, error)
	regionMu   sync.Mutex
	computeURL string
}

func (c *sessionHTTPClient) Do(req *http.Request) (*http.Response, error) {
	cloned := req.Clone(req.Context())
	var err error
	if c.token != nil {
		token, tokenErr := c.token(req.Context())
		if tokenErr != nil {
			return nil, tokenErr
		}
		cloned.Header.Set("Authorization", "Bearer "+token)
	}
	if req.URL.Scheme+"://"+req.URL.Host == computeDiscoveryURL {
		c.regionMu.Lock()
		computeURL := c.computeURL
		if computeURL == "" {
			computeURL, err = c.discover(req.Context())
			if err == nil {
				c.computeURL = computeURL
			}
		}
		c.regionMu.Unlock()
		if err != nil {
			return nil, err
		}
		cloned.URL, err = url.Parse(computeURL + req.URL.RequestURI())
		if err != nil {
			return nil, err
		}
	}
	return c.base.Do(cloned)
}
