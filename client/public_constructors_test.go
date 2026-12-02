package client_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/islo-labs/go-sdk/client"
	"github.com/islo-labs/go-sdk/option"
)

type constructorTransport func(*http.Request) (*http.Response, error)

func (f constructorTransport) Do(req *http.Request) (*http.Response, error) { return f(req) }

func TestPublishedClientConstructorsResolveCompute(t *testing.T) {
	for _, test := range []struct {
		name       string
		construct  func(...option.RequestOption) *client.Client
		credential string
		exchange   bool
	}{
		{"NewClient", client.NewClient, "session-jwt", false},
		{"NewIslo", client.NewIslo, "access-key", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("ISLO_API_KEY", "")
			t.Setenv("ISLO_COMPUTE_URL", "")
			var requests []string
			transport := constructorTransport(func(req *http.Request) (*http.Response, error) {
				requests = append(requests, req.URL.String())
				body := `{"items":[],"total":0,"limit":20,"offset":0}`
				switch req.URL.String() {
				case "https://control.example/auth/token":
					if !test.exchange {
						t.Error("session JWT constructor must not exchange credentials")
					}
					body = `{"session_token":"session-jwt","cookie_max_age":600}`
				case "https://control.example/tenants/regions":
					body = `{"items":[{"api_url":"https://wrong.example"},{"api_url":"https://tenant-compute.example","is_default":true}]}`
				case "https://tenant-compute.example/sandboxes":
				default:
					t.Errorf("unexpected destination: %s", req.URL)
				}
				if req.URL.Path != "/auth/token" && req.Header.Get("Authorization") != "Bearer session-jwt" {
					t.Errorf("missing session JWT on %s", req.URL)
				}
				return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
			})
			sdk := test.construct(option.WithAPIKey(test.credential), option.WithBaseURL("https://control.example"), option.WithHTTPClient(transport))
			if len(requests) != 0 {
				t.Fatal("construction must remain lazy")
			}
			for i := 0; i < 2; i++ {
				if _, err := sdk.Sandboxes.ListSandboxes(context.Background(), nil); err != nil {
					t.Fatal(err)
				}
			}
			expected := []string{"https://control.example/tenants/regions", "https://tenant-compute.example/sandboxes", "https://tenant-compute.example/sandboxes"}
			if test.exchange {
				expected = append([]string{"https://control.example/auth/token"}, expected...)
			}
			if strings.Join(requests, ",") != strings.Join(expected, ",") {
				t.Fatalf("got requests %v; want %v", requests, expected)
			}
		})
	}
}
