package llmchat

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ricochet2200/glimmer/inputs"
)

func TestModelsShapes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			t.Errorf("path %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[
			{"id":"basalt-1","name":"Basalt One","owned_by":"basalt","reasoning":{"supported_efforts":["xhigh","high","medium","low"],"default_effort":"xhigh"}},
			{"id":"oc-1","name":"OC One","owned_by":"opencode","capabilities":{"reasoning":{"effort":["low","high","max"]}}}
		]}`))
	}))
	defer srv.Close()
	c := NewClient(srv.URL + "/v1/")
	ms, err := c.Models(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) != 2 {
		t.Fatalf("len %d", len(ms))
	}
	if ms[0].ID != "basalt-1" || ms[0].Label != "Basalt One" || ms[0].Group != "basalt" {
		t.Errorf("first %+v", ms[0])
	}
	if got := ms[0].Efforts; len(got) != 4 || got[0] != "low" || got[1] != "medium" || got[2] != "high" || got[3] != "xhigh" {
		t.Errorf("efforts %v", got)
	}
	if ms[0].DefaultEffort != "xhigh" {
		t.Errorf("default %q", ms[0].DefaultEffort)
	}
	if ms[1].ID != "oc-1" || ms[1].Label != "OC One" || ms[1].Group != "opencode" {
		t.Errorf("second %+v", ms[1])
	}
	if got := ms[1].Efforts; len(got) != 3 || got[0] != "low" || got[1] != "high" || got[2] != "max" {
		t.Errorf("second efforts %v", got)
	}
	_ = inputs.ChatModel{}
}
