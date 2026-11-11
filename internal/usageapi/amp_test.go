package usageapi

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/yetone/magpie/internal/testenv"
	"github.com/yetone/magpie/internal/usage"
)

func TestReportedAmpHasOfficialIdentity(t *testing.T) {
	home := t.TempDir()
	testenv.SetHome(t, home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	held := Clients
	Clients = nil
	t.Cleanup(func() { Clients = held })
	usage.Append(usage.Record{Time: time.Now(), Source: usage.SourceReported, Agent: "amp", Provider: usage.UnknownProvider, Model: "gpt-6.1-sol", Input: 10, Output: 2})

	check := func(where, name, icon string) {
		t.Helper()
		if name != "Amp" || icon != "amp" {
			t.Errorf("%s: got name %q and icon %q, want Amp and amp", where, name, icon)
		}
	}
	l := LedgerPage(usage.All, usage.Filter{}, 0, 100)
	if len(l.Agents) != 1 || len(l.Rows) != 1 {
		t.Fatalf("ledger: %+v", l)
	}
	check("request filter", l.Agents[0].Name, l.Agents[0].Icon)
	check("request row", l.Rows[0].AgentName, l.Rows[0].Icon)
	if len(l.By["agent"]) != 1 {
		t.Fatalf("agent split: %+v", l.By["agent"])
	}
	for _, a := range l.By["agent"] {
		check("split by agent", a.Name, a.Icon)
	}
	s := State(usage.All)
	if len(s.Agents) != 1 {
		t.Fatalf("summary agents: %+v", s.Agents)
	}
	check("summary", s.Agents[0].Name, s.Agents[0].Icon)
	d, err := DayOf("", time.Local)
	if err != nil || len(d.Agents) != 1 {
		t.Fatalf("day: %+v, error: %v", d, err)
	}
	check("day card", d.Agents[0].Name, d.Agents[0].Icon)
}

func TestConfiguredAmpIdentityTakesPrecedence(t *testing.T) {
	held := Clients
	Clients = func() []Client { return []Client{{ID: "amp", Name: "Custom Amp", Icon: "custom-amp"}} }
	t.Cleanup(func() { Clients = held })
	a := clients()["amp"]
	if a.Name != "Custom Amp" || a.Icon != "custom-amp" {
		t.Fatalf("configured identity was overridden: %+v", a)
	}
	if clients()["unknown-agent"] != nil {
		t.Fatal("an unknown agent acquired a brand identity")
	}
}
