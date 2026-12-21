package setup

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// fakeNetBirdAPI plays NetBird's REST API for one account.
type fakeNetBirdAPI struct {
	groups    map[string]string // name -> id
	setupKeys []map[string]any  // bodies of POST /api/setup-keys
	settings  map[string]any    // the account's settings
	policies  string            // body of GET /api/policies
}

func (f *fakeNetBirdAPI) serve(t *testing.T) string {
	mux := http.NewServeMux()
	reply := func(w http.ResponseWriter, v any) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(v)
	}
	read := func(r *http.Request) map[string]any {
		var m map[string]any
		b, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(b, &m); err != nil {
			t.Errorf("%s %s: %v", r.Method, r.URL, err)
		}
		return m
	}
	mux.HandleFunc("GET /api/groups", func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		id, ok := f.groups[name]
		if !ok {
			w.WriteHeader(http.StatusNotFound) // as NetBird Cloud answers
			reply(w, map[string]any{"message": "group: " + name + " not found", "code": 404})
			return
		}
		reply(w, []map[string]any{{"id": id, "name": name}})
	})
	mux.HandleFunc("POST /api/groups", func(w http.ResponseWriter, r *http.Request) {
		name := read(r)["name"].(string)
		f.groups[name] = "g-" + name
		reply(w, map[string]any{"id": f.groups[name], "name": name})
	})
	mux.HandleFunc("POST /api/setup-keys", func(w http.ResponseWriter, r *http.Request) {
		f.setupKeys = append(f.setupKeys, read(r))
		reply(w, map[string]any{"id": "k1", "key": "A616097E-PLAIN", "valid": true})
	})
	mux.HandleFunc("GET /api/accounts", func(w http.ResponseWriter, r *http.Request) {
		reply(w, []map[string]any{{"id": "acc1", "settings": f.settings}})
	})
	mux.HandleFunc("PUT /api/accounts/acc1", func(w http.ResponseWriter, r *http.Request) {
		f.settings = read(r)["settings"].(map[string]any)
		reply(w, map[string]any{"id": "acc1", "settings": f.settings})
	})
	mux.HandleFunc("GET /api/policies", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, f.policies)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestNetBirdCreatesTheGroupAndAReusableEphemeralSetupKey(t *testing.T) {
	f := &fakeNetBirdAPI{groups: map[string]string{"All": "g-all"}}
	nb := NewNetBird(f.serve(t), "nbp_admin")
	ctx := t.Context()

	if id, err := nb.GroupID(ctx, NetBirdGroup); err != nil || id != "" {
		t.Fatalf("before: %q, %v", id, err)
	}
	id, err := nb.CreateGroup(ctx, NetBirdGroup)
	if err != nil || id != "g-boxcrate" || f.groups[NetBirdGroup] != id {
		t.Fatalf("create: %q, %v, %v", id, err, f.groups)
	}
	if again, err := nb.GroupID(ctx, NetBirdGroup); err != nil || again != id {
		t.Fatalf("after: %q, %v", again, err)
	}

	key, err := nb.CreateSetupKey(ctx, id)
	if err != nil || key != "A616097E-PLAIN" {
		t.Fatalf("setup key %q, %v", key, err)
	}
	want := map[string]any{"name": "boxcrate", "type": "reusable", "ephemeral": true, "expires_in": 0.0, "usage_limit": 0.0, "auto_groups": []any{"g-boxcrate"}}
	if len(f.setupKeys) != 1 || !reflect.DeepEqual(f.setupKeys[0], want) {
		t.Fatalf("setup key request %v\nwant %v", f.setupKeys, want)
	}
}

func TestNetBirdTurnsOnNameCollisionRejectionKeepingTheOtherSettings(t *testing.T) {
	f := &fakeNetBirdAPI{settings: map[string]any{
		"peer_login_expiration_enabled": true, "peer_login_expiration": 86400.0,
		"peer_inactivity_expiration_enabled": false, "peer_inactivity_expiration": 600.0,
		"regular_users_view_blocked": true, "peer_expose_enabled": false, "peer_expose_groups": []any{},
	}}
	nb := NewNetBird(f.serve(t), "nbp_admin")
	if on, err := nb.RejectsNameCollisions(t.Context()); err != nil || on {
		t.Fatalf("before: %v, %v", on, err)
	}
	if err := nb.RejectNameCollisions(t.Context()); err != nil {
		t.Fatal(err)
	}
	if on, err := nb.RejectsNameCollisions(t.Context()); err != nil || !on {
		t.Fatalf("after: %v, %v", on, err)
	}
	for k, v := range map[string]any{"peer_login_expiration": 86400.0, "regular_users_view_blocked": true, "peer_inactivity_expiration": 600.0} {
		if !reflect.DeepEqual(f.settings[k], v) {
			t.Errorf("%s = %v, want %v (settings %v)", k, f.settings[k], v, f.settings)
		}
	}
}

func TestNetBirdFindsAPolicyReachingTheGroup(t *testing.T) {
	rule := func(enabled bool, action, src, dst string, bidi bool) string {
		b, _ := json.Marshal(map[string]any{"name": "r", "enabled": enabled, "action": action, "bidirectional": bidi, "protocol": "all",
			"sources": []map[string]any{{"id": src, "name": src}}, "destinations": []map[string]any{{"id": dst, "name": dst}}})
		return string(b)
	}
	policy := func(name string, enabled bool, rule string) string {
		return `[{"name":"` + name + `","enabled":` + map[bool]string{true: "true", false: "false"}[enabled] + `,"rules":[` + rule + `]}]`
	}
	for _, c := range []struct {
		policies, want string
	}{
		{`[]`, ""},
		{policy("p", true, rule(true, "accept", "owner", "g-boxcrate", false)), "p"},
		{policy("p", true, `{"name":"r","enabled":true,"action":"accept","protocol":"all","sources":[{"id":"x","name":"All"}],"destinations":[{"id":"y","name":"All"}]}`), "p"},
		{policy("p", true, rule(true, "accept", "g-boxcrate", "owner", true)), "p"},
		{policy("p", true, rule(true, "accept", "g-boxcrate", "owner", false)), ""},
		{policy("p", false, rule(true, "accept", "owner", "g-boxcrate", false)), ""},
		{policy("p", true, rule(false, "accept", "owner", "g-boxcrate", false)), ""},
		{policy("p", true, rule(true, "drop", "owner", "g-boxcrate", false)), ""},
		{`[{"name":"p","enabled":true,"rules":[{"name":"r","enabled":true,"action":"accept","protocol":"all"}]}]`, ""},
	} {
		f := &fakeNetBirdAPI{policies: c.policies}
		got, err := NewNetBird(f.serve(t), "nbp_admin").PolicyReaching(t.Context(), "g-boxcrate")
		if err != nil || got != c.want {
			t.Errorf("%s: got %q, %v; want %q", c.policies, got, err, c.want)
		}
	}
}
