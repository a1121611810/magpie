package agent

import (
	"testing"

	"github.com/yetone/magpie/internal/edit"
	"github.com/yetone/magpie/internal/gateway"
)

// MiniMax Code shares one config.yaml between the CLI and Desktop. Its
// bili prefix must stay on magpie's provider through a model pick and a
// sync, and turning bili off must put the provider back on the gateway
// (#10426).
func TestMiniMaxThroughBiliPrefix(t *testing.T) {
	home, path := miniMaxHome(t)
	a := miniMax(home)
	if err := a.Field("model").Set("magpie/think/deep"); err != nil {
		t.Fatal(err)
	}
	const prefix = "http://127.0.0.1:8787/bili/"
	check := func(when, want string) {
		t.Helper()
		if got := MiniMaxURL(a); got != want {
			t.Fatalf("%s: baseURL = %q, want %q", when, got, want)
		}
		if got := a.Check(); got != "" {
			t.Fatalf("%s: wiring %s", when, got)
		}
	}
	check("before", gateway.URL())
	if err := MiniMaxThrough(a, prefix); err != nil {
		t.Fatal(err)
	}
	check("on", prefix+gateway.URL())
	if err := a.Field("model").Set("magpie/think/v1.5-flash"); err != nil {
		t.Fatal(err)
	}
	check("pick", prefix+gateway.URL())
	if err := a.Sync(); err != nil {
		t.Fatal(err)
	}
	check("sync", prefix+gateway.URL())
	if err := edit.SetYAML(path, edit.KV{Path: "custom_provider.magpie.options.baseURL", Value: prefix + "http://127.0.0.1:19425"}); err != nil {
		t.Fatal(err)
	}
	if err := a.Sync(); err != nil {
		t.Fatal(err)
	}
	check("moved gateway", prefix+gateway.URL())
	if err := MiniMaxThrough(a, ""); err != nil {
		t.Fatal(err)
	}
	check("off", gateway.URL())
}

func TestMiniMaxThroughRequiresConnection(t *testing.T) {
	for _, a := range []*Agent{nil, {ID: "codex"}} {
		if err := MiniMaxThrough(a, "http://127.0.0.1:8787/bili/"); err == nil {
			t.Fatal("a different agent was accepted")
		}
	}
	if got := MiniMaxURL(nil); got != "" {
		t.Fatalf("nil MiniMaxURL = %q", got)
	}
	home, _ := miniMaxHome(t)
	if err := MiniMaxThrough(miniMax(home), "http://127.0.0.1:8787/bili/"); err == nil {
		t.Fatal("MiniMax Code was put through bili while disconnected")
	}
}
