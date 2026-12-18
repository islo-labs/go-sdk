package client

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	api "github.com/islo-labs/go-sdk"
	"github.com/islo-labs/go-sdk/option"
)

type offlineHTTPClient func(*http.Request) (*http.Response, error)

func (f offlineHTTPClient) Do(req *http.Request) (*http.Response, error) { return f(req) }

func offlineResponse(req *http.Request, status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: req}
}

func TestNewIslo_ForwardsEnvironmentAndGeneratedOptions(t *testing.T) {
	t.Setenv("ISLO_BASE_URL", "https://env-control.example")
	t.Setenv("ISLO_COMPUTE_URL", "https://env-compute.example")
	for _, pointer := range []bool{false, true} {
		t.Run(fmt.Sprintf("pointer=%v", pointer), func(t *testing.T) {
			var requests []*http.Request
			transport := offlineHTTPClient(func(req *http.Request) (*http.Response, error) {
				requests = append(requests, req.Clone(req.Context()))
				if req.URL.Path == "/control/auth/token" {
					return offlineResponse(req, 200, `{"session_token":"offline-jwt","cookie_max_age":600}`), nil
				}
				return offlineResponse(req, 503, `{}`), nil
			})
			env := api.Environment{Control: "https://private-control.example/control", Compute: "https://private-compute.example/compute"}
			environmentOption := option.WithEnvironment(env)
			if pointer {
				environmentOption.Environment = &env
			}
			c := NewIslo(
				option.WithAPIKey(fmt.Sprintf("ak_offline_%v", pointer)), environmentOption,
				option.WithHTTPClient(transport), option.WithAPIVersion("2099-01-01"),
				option.WithMaxAttempts(7), option.WithoutRetries(),
				option.WithMaxStreamBufSize(8192), option.WithMaxStreamReconnectAttempts(9), option.WithoutStreamReconnection(),
				option.WithHTTPHeader(http.Header{"X-Custom": {"retained"}}),
				option.WithQueryParameters(url.Values{"custom": {"retained"}}),
				option.WithBodyProperties(map[string]interface{}{"custom": "retained"}),
			)
			_, _ = c.Credits.GetCreditBalance(context.Background())
			_, _ = c.Sandboxes.ListSandboxes(context.Background(), nil)
			if len(requests) != 3 {
				t.Fatalf("got %d requests; expected one exchange and two API attempts (retries disabled)", len(requests))
			}
			expected := []string{"https://private-control.example/control/auth/token", "https://private-control.example/control/credits/balance", "https://private-compute.example/compute/sandboxes"}
			for i, req := range requests {
				actual := req.URL.Scheme + "://" + req.URL.Host + req.URL.Path
				if actual != expected[i] {
					t.Errorf("request %d reached %s, expected %s", i, actual, expected[i])
				}
				if i > 0 {
					if req.Header.Get("Authorization") != "Bearer offline-jwt" || req.Header.Get("X-Islo-Api-Version") != "2099-01-01" {
						t.Errorf("auth/version options not forwarded: %v", req.Header)
					}
					if req.Header.Get("X-Custom") != "retained" {
						t.Error("custom header option not forwarded")
					}
				}
			}
			if c.options.MaxAttempts != 7 || !c.options.DisableRetries || c.options.MaxBufSize != 8192 || c.options.MaxStreamReconnectAttempts != 9 || !c.options.DisableStreamReconnection || c.options.BodyProperties["custom"] != "retained" || c.options.QueryParameters.Get("custom") != "retained" {
				t.Fatal("generated retry/stream/body options were lost")
			}
		})
	}
}

func TestNewIslo_BaseURLOverridesOnlyEnvironmentControl(t *testing.T) {
	t.Setenv("ISLO_BASE_URL", "https://env-control.example")
	t.Setenv("ISLO_COMPUTE_URL", "https://env-compute.example")
	var hosts []string
	transport := offlineHTTPClient(func(req *http.Request) (*http.Response, error) {
		hosts = append(hosts, req.URL.Host)
		if req.URL.Path == "/auth/token" {
			return offlineResponse(req, 200, `{"session_token":"override-jwt","cookie_max_age":600}`), nil
		}
		return offlineResponse(req, 404, `{}`), nil
	})
	c := NewIslo(option.WithAPIKey("ak_override"), option.WithBaseURL("https://override-control.example"),
		option.WithEnvironment(api.Environment{Control: "https://private-control.example", Compute: "https://private-compute.example"}),
		option.WithHTTPClient(transport))
	_, _ = c.Credits.GetCreditBalance(context.Background())
	_, _ = c.Sandboxes.ListSandboxes(context.Background(), nil)
	if strings.Join(hosts, ",") != "override-control.example,override-control.example,private-compute.example" {
		t.Fatalf("wrong auth/control/compute locality: %v", hosts)
	}
}

func TestNewIslo_ForwardsBearerFunctionWithoutKeyExchange(t *testing.T) {
	for _, envKey := range []string{"", "ak_should_not_exchange"} {
		t.Run(fmt.Sprintf("env-key=%v", envKey != ""), func(t *testing.T) {
			t.Setenv("ISLO_API_KEY", envKey)
			requests, tokens := 0, 0
			transport := offlineHTTPClient(func(req *http.Request) (*http.Response, error) {
				requests++
				if req.URL.Host != "private-control.example" || req.URL.Path != "/credits/balance" || req.Header.Get("Authorization") != "Bearer explicit-jwt" {
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL)
				}
				return offlineResponse(req, 404, `{}`), nil
			})
			c := NewIslo(option.WithAPIKeyFunc(func() (string, error) { tokens++; return "explicit-jwt", nil }),
				option.WithEnvironment(api.Environment{Control: "https://private-control.example"}), option.WithHTTPClient(transport))
			_, _ = c.Credits.GetCreditBalance(context.Background())
			if requests != 1 || tokens != 1 {
				t.Fatalf("got %d requests and %d token evaluations; expected one of each and no key exchange", requests, tokens)
			}
		})
	}
}

func TestEventTypesTransport(t *testing.T) {
	t.Setenv("ISLO_API_KEY", "")
	const detail = `{"type":"ci.result","source":"https://app.islo.dev","subject_rule":"factories/example","dataschema":"https://api.islo.dev/event-types/ci.result/schemas/hash?factory_id=my-factory","schema_version":"hash","data_schema":{"type":"object","$defs":{"value":{"type":"string"}}},"artifact_types":[],"artifact_schemas":{},"example":null,"published":false}`
	const schema = `{"type":"object","$defs":{"value":{"type":"string"}}}`
	var paths []string
	transport := offlineHTTPClient(func(req *http.Request) (*http.Response, error) {
		paths = append(paths, req.URL.Path)
		if req.URL.Host != "control.example.com" || req.Method != http.MethodGet {
			t.Errorf("unexpected endpoint: %s %s", req.Method, req.URL)
		}
		if req.URL.Query().Get("factory_id") != "my-factory" {
			t.Errorf("Factory scope missing: %s", req.URL)
		}
		if req.Header.Get("Authorization") != "Bearer offline-token" {
			t.Errorf("authorization not forwarded")
		}
		body := detail
		switch req.URL.Path {
		case "/event-types":
			body = `{"items":[` + detail + `]}`
		case "/event-types/ci.result/schemas/hash":
			body = schema
		}
		return offlineResponse(req, 200, body), nil
	})
	c := NewIslo(option.WithAPIKeyFunc(func() (string, error) { return "offline-token", nil }),
		option.WithEnvironment(api.Environment{Control: "https://control.example.com", Compute: "https://compute.example.com"}),
		option.WithHTTPClient(transport))
	factory := "my-factory"
	page, err := c.EventTypes.GetEventTypes(context.Background(), &api.GetEventTypesRequest{FactoryID: &factory})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.Items[0].Published || page.Items[0].Type != "ci.result" {
		t.Fatalf("unexpected catalog: %+v", page)
	}
	item, err := c.EventTypes.GetEventType(context.Background(), &api.GetEventTypeRequest{Type: "ci.result", FactoryID: &factory})
	if err != nil {
		t.Fatal(err)
	}
	if item.DataSchema["$defs"] == nil || item.SchemaVersion != "hash" {
		t.Fatalf("schema metadata lost: %+v", item)
	}
	dataSchema, err := c.EventTypes.GetEventTypeSchema(context.Background(), &api.GetEventTypeSchemaRequest{Type: "ci.result", Version: "hash", FactoryID: &factory})
	if err != nil {
		t.Fatal(err)
	}
	if dataSchema["$defs"] == nil || len(paths) != 3 || paths[2] != "/event-types/ci.result/schemas/hash" {
		t.Fatalf("unexpected schema or paths: %+v %+v", dataSchema, paths)
	}
}
