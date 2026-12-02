package client

import (
	"context"
	"net/http"
	"strings"
	"testing"

	api "github.com/islo-labs/go-sdk"
	"github.com/islo-labs/go-sdk/option"
)

func TestNewClient_DiscoversDefaultRegionWithSessionJWT(t *testing.T) {
	for _, suppliedToken := range []option.RequestOption{
		option.WithAPIKey("session-jwt"),
		option.WithAPIKeyFunc(func() (string, error) { return "session-jwt", nil }),
	} {
		t.Run("session token", func(t *testing.T) {
			t.Setenv("ISLO_API_KEY", "")
			t.Setenv("ISLO_COMPUTE_URL", "")
			var urls []string
			transport := offlineHTTPClient(func(req *http.Request) (*http.Response, error) {
				urls = append(urls, req.URL.String())
				if req.Header.Get("Authorization") != "Bearer session-jwt" {
					t.Errorf("missing session JWT on %s", req.URL)
				}
				if req.URL.String() == "https://control.example/api/tenants/regions" {
					return offlineResponse(req, 200, `{"items":[{"api_url":"https://wrong.example"},{"api_url":"https://compute.example/prefix","is_default":true}]}`), nil
				}
				if req.URL.String() != "https://compute.example/prefix/sandboxes" {
					t.Errorf("unexpected destination: %s", req.URL)
				}
				return offlineResponse(req, 200, `{"items":[],"total":0,"limit":20,"offset":0}`), nil
			})
			c := NewClient(suppliedToken, option.WithBaseURL("https://control.example/api"),
				option.WithEnvironment(api.Environment{Compute: "https://ignored-explicit.example"}), option.WithHTTPClient(transport))
			if len(urls) != 0 {
				t.Fatal("construction must not make requests")
			}
			for i := 0; i < 2; i++ {
				if _, err := c.Sandboxes.ListSandboxes(context.Background(), nil); err != nil {
					t.Fatal(err)
				}
			}
			if len(urls) != 3 {
				t.Fatalf("expected one discovery and two compute calls: %v", urls)
			}
		})
	}
}

func TestNewClient_ComputeEnvSkipsDiscoveryAndKeyExchange(t *testing.T) {
	t.Setenv("ISLO_API_KEY", "ambient-session-jwt")
	t.Setenv("ISLO_BASE_URL", "https://control.example")
	t.Setenv("ISLO_COMPUTE_URL", "https://env-compute.example/prefix")
	var urls []string
	transport := offlineHTTPClient(func(req *http.Request) (*http.Response, error) {
		urls = append(urls, req.URL.String())
		if req.Header.Get("Authorization") != "Bearer ambient-session-jwt" {
			t.Errorf("missing session JWT")
		}
		return offlineResponse(req, 404, `{}`), nil
	})
	c := NewClient(option.WithEnvironment(api.Environment{Compute: "https://ignored-explicit.example"}), option.WithHTTPClient(transport))
	_, _ = c.Credits.GetCreditBalance(context.Background())
	_, _ = c.Sandboxes.ListSandboxes(context.Background(), nil)
	if strings.Join(urls, ",") != "https://control.example/credits/balance,https://env-compute.example/prefix/sandboxes" {
		t.Fatalf("unexpected requests: %v", urls)
	}
}

func TestNewClient_DiscoveryFailuresNeverReachCompute(t *testing.T) {
	for _, body := range []string{`{"items":[]}`, `{"items":[{"is_default":true,"api_url":""}]}`, `unauthorized`} {
		t.Run(body, func(t *testing.T) {
			t.Setenv("ISLO_COMPUTE_URL", "")
			calls := 0
			transport := offlineHTTPClient(func(req *http.Request) (*http.Response, error) {
				calls++
				if req.URL.String() != "https://control.example/tenants/regions" {
					t.Errorf("unexpected destination: %s", req.URL)
				}
				status := 200
				if body == "unauthorized" {
					status = 401
				}
				return offlineResponse(req, status, body), nil
			})
			c := NewClient(option.WithAPIKey("jwt"), option.WithBaseURL("https://control.example"), option.WithHTTPClient(transport), option.WithoutRetries())
			_, err := c.Sandboxes.ListSandboxes(context.Background(), nil)
			if err == nil || (!strings.Contains(err.Error(), "default region") && !strings.Contains(err.Error(), "401")) {
				t.Errorf("unexpected error: %v", err)
			}
			if calls != 1 {
				t.Fatalf("expected discovery only, got %d calls", calls)
			}
		})
	}
}
