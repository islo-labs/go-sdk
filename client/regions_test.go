package client

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	api "github.com/islo-labs/go-sdk"
	"github.com/islo-labs/go-sdk/option"
)

func TestNewIslo_DiscoversDefaultRegionOnce(t *testing.T) {
	t.Setenv("ISLO_API_KEY", "")
	t.Setenv("ISLO_COMPUTE_URL", "")
	var mu sync.Mutex
	var urls []string
	transport := offlineHTTPClient(func(req *http.Request) (*http.Response, error) {
		mu.Lock()
		urls = append(urls, req.URL.String())
		mu.Unlock()
		if req.Header.Get("Authorization") != "Bearer jwt-regions" {
			t.Errorf("missing authentication on %s", req.URL)
		}
		if req.URL.String() == "https://control.example/api/tenants/regions" {
			return offlineResponse(req, 200, `{"items":[{"api_url":"https://wrong.example"},{"api_url":"https://compute.example/prefix","is_default":true}],"next_cursor":null}`), nil
		}
		if req.URL.String() != "https://compute.example/prefix/sandboxes" {
			t.Errorf("unexpected destination: %s", req.URL)
		}
		return offlineResponse(req, 200, `{"items":[],"limit":20,"offset":0,"total":0}`), nil
	})
	client := NewIslo(option.WithBaseURL("https://control.example/api"),
		option.WithEnvironment(api.Environment{Compute: "https://ignored-explicit.example"}),
		option.WithAPIKeyFunc(func() (string, error) { return "jwt-regions", nil }), option.WithHTTPClient(transport))
	if len(urls) != 0 {
		t.Fatal("construction must be lazy")
	}
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := client.Sandboxes.ListSandboxes(context.Background(), nil); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if len(urls) != 4 {
		t.Fatalf("expected one discovery and three compute requests: %v", urls)
	}
}

func TestNewIslo_DiscoveryFailuresNeverReachCompute(t *testing.T) {
	for _, body := range []string{`{"items":[]}`, `{"items":[{"is_default":true,"api_url":""}]}`, `{"items":[{"is_default":true,"api_url":"file:///tmp/compute"}]}`, `unauthorized`} {
		t.Run(body, func(t *testing.T) {
			t.Setenv("ISLO_COMPUTE_URL", "")
			calls := 0
			transport := offlineHTTPClient(func(req *http.Request) (*http.Response, error) {
				calls++
				if req.URL.String() != "https://control.example/tenants/regions" {
					t.Fatalf("unexpected request: %s", req.URL)
				}
				status := 200
				if body == "unauthorized" {
					status = 401
				}
				return offlineResponse(req, status, body), nil
			})
			client := NewIslo(option.WithBaseURL("https://control.example"),
				option.WithAPIKeyFunc(func() (string, error) { return "jwt", nil }), option.WithHTTPClient(transport), option.WithoutRetries())
			_, err := client.Sandboxes.ListSandboxes(context.Background(), nil)
			if err == nil || (!strings.Contains(err.Error(), "default region") && !strings.Contains(err.Error(), "401")) {
				t.Fatalf("unexpected error: %v", err)
			}
			if calls != 1 {
				t.Fatal(fmt.Sprintf("expected discovery only, got %d calls", calls))
			}
		})
	}
}

func TestNewIslo_DiscoveryUsesAPIKeyExchange(t *testing.T) {
	t.Setenv("ISLO_COMPUTE_URL", "")
	var paths []string
	transport := offlineHTTPClient(func(req *http.Request) (*http.Response, error) {
		paths = append(paths, req.URL.Path)
		if req.URL.Path == "/auth/token" {
			return offlineResponse(req, 200, `{"session_token":"jwt-exchanged-regions","cookie_max_age":600}`), nil
		}
		if req.Header.Get("Authorization") != "Bearer jwt-exchanged-regions" {
			t.Fatalf("missing bearer: %s", req.URL)
		}
		if req.URL.Path == "/tenants/regions" {
			return offlineResponse(req, 200, `{"items":[{"api_url":"https://compute.example","is_default":true}]}`), nil
		}
		if req.URL.String() != "https://compute.example/sandboxes" {
			t.Fatalf("unexpected compute URL: %s", req.URL)
		}
		return offlineResponse(req, 200, `{"items":[],"total":0,"limit":20,"offset":0}`), nil
	})
	client := NewIslo(option.WithBaseURL("https://control.example"), option.WithAPIKey("ak-region-discovery"), option.WithHTTPClient(transport))
	if _, err := client.Sandboxes.ListSandboxes(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if strings.Join(paths, ",") != "/auth/token,/tenants/regions,/sandboxes" {
		t.Fatalf("unexpected requests: %v", paths)
	}
}
