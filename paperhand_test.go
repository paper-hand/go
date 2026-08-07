package paperhand

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// newTestClient stands up a mock HTTP server with the given handler and returns
// a client pointed at it, plus a cleanup func registered on t. The API key is
// fixed so header assertions are deterministic.
func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return NewClient("ph_test_key", WithBaseURL(server.URL))
}

func TestNewClientFallsBackToEnv(t *testing.T) {
	t.Setenv("PAPERHAND_API_KEY", "ph_from_env")

	c := NewClient("")
	if c.apiKey != "ph_from_env" {
		t.Fatalf("apiKey = %q, want %q", c.apiKey, "ph_from_env")
	}

	// An explicit key must take precedence over the environment variable.
	c = NewClient("ph_explicit")
	if c.apiKey != "ph_explicit" {
		t.Fatalf("apiKey = %q, want %q", c.apiKey, "ph_explicit")
	}
}

func TestVMsCreate(t *testing.T) {
	var (
		gotMethod string
		gotPath   string
		gotAuth   string
		gotType   string
		gotBody   map[string]any
	)

	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotType = r.Header.Get("Content-Type")

		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		if err := json.Unmarshal(raw, &gotBody); err != nil {
			t.Fatalf("unmarshal body: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"instanceId":"vm_abc123"}`)
	})

	vm, err := c.VMs.Create(Config{
		VCPU:        4,
		Memory:      "8GB",
		Region:      RegionUSEast,
		IdleTimeout: 300,
		Description: "test box",
		Template:    "node-22", // must NOT be serialized
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != routeVMCreate {
		t.Errorf("path = %q, want %q", gotPath, routeVMCreate)
	}
	if gotAuth != "Bearer ph_test_key" {
		t.Errorf("Authorization = %q, want %q", gotAuth, "Bearer ph_test_key")
	}
	if gotType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", gotType)
	}

	// VCPU serializes as "vCPU", not "vcpu".
	if _, ok := gotBody["vCPU"]; !ok {
		t.Errorf("body missing %q key; body = %v", "vCPU", gotBody)
	}
	if _, ok := gotBody["vcpu"]; ok {
		t.Errorf("body must not contain %q key; body = %v", "vcpu", gotBody)
	}
	if v, _ := gotBody["vCPU"].(float64); v != 4 {
		t.Errorf("vCPU = %v, want 4", gotBody["vCPU"])
	}

	// Storage and Type default when empty.
	if gotBody["storage"] != "4GB" {
		t.Errorf("storage = %v, want 4GB", gotBody["storage"])
	}
	if gotBody["type"] != "linux/amd64" {
		t.Errorf("type = %v, want linux/amd64", gotBody["type"])
	}

	// Optional fields are forwarded. A typed Region marshals as its wire string.
	if gotBody["region"] != "us-east" {
		t.Errorf("region = %v, want us-east", gotBody["region"])
	}
	if v, _ := gotBody["idleTimeout"].(float64); v != 300 {
		t.Errorf("idleTimeout = %v, want 300", gotBody["idleTimeout"])
	}
	if gotBody["description"] != "test box" {
		t.Errorf("description = %v, want 'test box'", gotBody["description"])
	}

	// Template is json:"-" and must never appear on the wire.
	if _, ok := gotBody["template"]; ok {
		t.Errorf("body must not contain %q key; body = %v", "template", gotBody)
	}

	if vm == nil {
		t.Fatal("Create returned nil VM")
	}
	if vm.ID != "vm_abc123" {
		t.Errorf("vm.ID = %q, want %q", vm.ID, "vm_abc123")
	}
}

func TestVMsCreateRespectsExplicitDefaults(t *testing.T) {
	var gotBody map[string]any

	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		_, _ = io.WriteString(w, `{"instanceId":"vm_1"}`)
	})

	if _, err := c.VMs.Create(Config{VCPU: 2, Memory: "4GB", Storage: "10GB", Type: "linux/arm64"}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if gotBody["storage"] != "10GB" {
		t.Errorf("storage = %v, want 10GB (should not be overwritten)", gotBody["storage"])
	}
	if gotBody["type"] != "linux/arm64" {
		t.Errorf("type = %v, want linux/arm64 (should not be overwritten)", gotBody["type"])
	}
}

func TestVMsCreateBindsShelves(t *testing.T) {
	var gotBody map[string]any

	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(raw, &gotBody); err != nil {
			t.Fatalf("unmarshal body: %v", err)
		}
		_, _ = io.WriteString(w, `{"instanceId":"vm_1","shelves":["shelf_1"]}`)
	})

	if _, err := c.VMs.Create(Config{
		VCPU:   1,
		Memory: "1GB",
		Shelves: []ShelfBinding{
			{ID: "shelf_existing"},
			{Slug: "exports", CreateIfSlugNotExist: true, ErrOnCreateDuplicate: true},
		},
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}

	shelves, ok := gotBody["shelves"].([]any)
	if !ok {
		t.Fatalf("shelves missing or wrong type; body = %v", gotBody)
	}
	if len(shelves) != 2 {
		t.Fatalf("got %d shelves, want 2; shelves = %v", len(shelves), shelves)
	}

	first, _ := shelves[0].(map[string]any)
	if first["id"] != "shelf_existing" {
		t.Errorf("shelves[0].id = %v, want shelf_existing", first["id"])
	}
	// A binding by id must not carry slug-only fields.
	if _, ok := first["slug"]; ok {
		t.Errorf("shelves[0] must not contain %q; got %v", "slug", first)
	}

	second, _ := shelves[1].(map[string]any)
	if second["slug"] != "exports" {
		t.Errorf("shelves[1].slug = %v, want exports", second["slug"])
	}
	if second["createIfSlugNotExist"] != true {
		t.Errorf("shelves[1].createIfSlugNotExist = %v, want true", second["createIfSlugNotExist"])
	}
	if second["errOnCreateDuplicate"] != true {
		t.Errorf("shelves[1].errOnCreateDuplicate = %v, want true", second["errOnCreateDuplicate"])
	}
}

func TestVMsCreateOmitsShelvesWhenEmpty(t *testing.T) {
	var gotBody map[string]any

	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		_, _ = io.WriteString(w, `{"instanceId":"vm_1"}`)
	})

	if _, err := c.VMs.Create(Config{VCPU: 1, Memory: "1GB"}); err != nil {
		t.Fatalf("Create: %v", err)
	}
	// An empty slice is json:"...,omitempty" and must not appear on the wire.
	if _, ok := gotBody["shelves"]; ok {
		t.Errorf("body must not contain %q key when unset; body = %v", "shelves", gotBody)
	}
}

func TestVMExec(t *testing.T) {
	var (
		gotPath string
		gotBody execRequest
	)

	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		raw, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(raw, &gotBody); err != nil {
			t.Fatalf("unmarshal body: %v", err)
		}
		_, _ = io.WriteString(w, `{"stdout":"ok\n","stderr":""}`)
	})

	vm := &VM{ID: "vm_exec", client: c}
	res, err := vm.Exec(ExecConfig{Command: "npm test"})
	if err != nil {
		t.Fatalf("Exec: %v", err)
	}

	if gotPath != routeVMExec {
		t.Errorf("path = %q, want %q", gotPath, routeVMExec)
	}
	if gotBody.InstanceID != "vm_exec" {
		t.Errorf("instanceId = %q, want vm_exec", gotBody.InstanceID)
	}
	if gotBody.Command != "npm test" {
		t.Errorf("command = %q, want 'npm test'", gotBody.Command)
	}
	if res.Stdout != "ok\n" {
		t.Errorf("Stdout = %q, want %q", res.Stdout, "ok\n")
	}
	if res.Stderr != "" {
		t.Errorf("Stderr = %q, want empty", res.Stderr)
	}
}

func TestVMExecDefaultsWhenAbsent(t *testing.T) {
	// A response omitting stdout/stderr should leave them as the "" zero value.
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"instance":{"id":"vm_x"}}`)
	})

	vm := &VM{ID: "vm_x", client: c}
	res, err := vm.Exec(ExecConfig{Command: "true"})
	if err != nil {
		t.Fatalf("Exec: %v", err)
	}
	if res.Stdout != "" {
		t.Errorf("Stdout = %q, want empty", res.Stdout)
	}
	if res.Stderr != "" {
		t.Errorf("Stderr = %q, want empty", res.Stderr)
	}
}

func TestVMPause(t *testing.T) {
	var (
		gotPath string
		gotBody instanceRequest
	)

	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		raw, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(raw, &gotBody); err != nil {
			t.Fatalf("unmarshal body: %v", err)
		}
		w.WriteHeader(http.StatusOK)
	})

	vm := &VM{ID: "vm_pause", client: c}
	if err := vm.Pause(); err != nil {
		t.Fatalf("Pause: %v", err)
	}
	if gotPath != routeVMPause {
		t.Errorf("path = %q, want %q", gotPath, routeVMPause)
	}
	if gotBody.InstanceID != "vm_pause" {
		t.Errorf("instanceId = %q, want vm_pause", gotBody.InstanceID)
	}
}

func TestVMDestroy(t *testing.T) {
	var (
		gotPath string
		gotBody instanceRequest
	)

	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		raw, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(raw, &gotBody); err != nil {
			t.Fatalf("unmarshal body: %v", err)
		}
		w.WriteHeader(http.StatusOK)
	})

	vm := &VM{ID: "vm_kill", client: c}
	if err := vm.Destroy(); err != nil {
		t.Fatalf("Destroy: %v", err)
	}
	if gotPath != routeVMTerminate {
		t.Errorf("path = %q, want %q", gotPath, routeVMTerminate)
	}
	if gotBody.InstanceID != "vm_kill" {
		t.Errorf("instanceId = %q, want vm_kill", gotBody.InstanceID)
	}
}

func TestErrorResponse(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"error":"invalid config"}`)
	})

	_, err := c.VMs.Create(Config{VCPU: 1, Memory: "1GB"})
	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	var apiErr *Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("error is not *Error: %T (%v)", err, err)
	}
	if apiErr.Status != http.StatusBadRequest {
		t.Errorf("Status = %d, want %d", apiErr.Status, http.StatusBadRequest)
	}
	if apiErr.Message != "invalid config" {
		t.Errorf("Message = %q, want %q", apiErr.Message, "invalid config")
	}
}

func TestTemplatesList(t *testing.T) {
	// Templates are static and require no HTTP, so a bare client is fine.
	c := NewClient("ph_test_key")

	templates, err := c.Templates.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	want := []Template{
		{ID: "node-22", Name: "node-22"},
		{ID: "python-3.12", Name: "python-3.12"},
		{ID: "go-1.23", Name: "go-1.23"},
		{ID: "rust-1.82", Name: "rust-1.82"},
	}
	if len(templates) != len(want) {
		t.Fatalf("got %d templates, want %d", len(templates), len(want))
	}
	for i, tmpl := range templates {
		if tmpl != want[i] {
			t.Errorf("template[%d] = %+v, want %+v", i, tmpl, want[i])
		}
	}
}

func TestShelvesCreate(t *testing.T) {
	var (
		gotMethod string
		gotPath   string
		gotAuth   string
		gotType   string
		gotBody   map[string]any
	)

	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")
		gotType = r.Header.Get("Content-Type")

		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		if err := json.Unmarshal(raw, &gotBody); err != nil {
			t.Fatalf("unmarshal body: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"shelfId":"shelf_abc123","slug":"my-shelf"}`)
	})

	shelf, err := c.Shelves.Create(ShelfConfig{
		Name:    "My Shelf",
		Privacy: ShelfPrivacyRestricted,
		UserIDs: []string{"user_1", "user_2"},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if gotPath != routeShelvesCreate {
		t.Errorf("path = %q, want %q", gotPath, routeShelvesCreate)
	}
	if gotAuth != "Bearer ph_test_key" {
		t.Errorf("Authorization = %q, want %q", gotAuth, "Bearer ph_test_key")
	}
	if gotType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", gotType)
	}

	if gotBody["name"] != "My Shelf" {
		t.Errorf("name = %v, want 'My Shelf'", gotBody["name"])
	}
	if gotBody["privacy"] != "restricted" {
		t.Errorf("privacy = %v, want restricted", gotBody["privacy"])
	}

	// userIds are forwarded when provided.
	members, ok := gotBody["userIds"].([]any)
	if !ok {
		t.Fatalf("userIds missing or wrong type; body = %v", gotBody)
	}
	if len(members) != 2 || members[0] != "user_1" || members[1] != "user_2" {
		t.Errorf("userIds = %v, want [user_1 user_2]", members)
	}

	if shelf == nil {
		t.Fatal("Create returned nil Shelf")
	}
	if shelf.ID != "shelf_abc123" {
		t.Errorf("shelf.ID = %q, want %q", shelf.ID, "shelf_abc123")
	}
	if shelf.Slug != "my-shelf" {
		t.Errorf("shelf.Slug = %q, want %q", shelf.Slug, "my-shelf")
	}
}

func TestShelvesGet(t *testing.T) {
	var (
		gotMethod string
		gotPath   string
		gotAuth   string
	)

	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAuth = r.Header.Get("Authorization")

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"shelf":{"_id":"shelf_abc123","_creationTime":1700000000000,"name":"My Reports","slug":"my_reports","privacy":"public"}}`)
	})

	shelf, err := c.Shelves.Get("my_reports")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}

	if gotMethod != http.MethodGet {
		t.Errorf("method = %q, want GET", gotMethod)
	}
	if want := routeShelfGet + "/my_reports"; gotPath != want {
		t.Errorf("path = %q, want %q", gotPath, want)
	}
	if gotAuth != "Bearer ph_test_key" {
		t.Errorf("Authorization = %q, want %q", gotAuth, "Bearer ph_test_key")
	}

	if shelf == nil {
		t.Fatal("Get returned nil ShelfDetails")
	}
	if shelf.ID != "shelf_abc123" {
		t.Errorf("shelf.ID = %q, want %q", shelf.ID, "shelf_abc123")
	}
	if shelf.Name != "My Reports" {
		t.Errorf("shelf.Name = %q, want %q", shelf.Name, "My Reports")
	}
	if shelf.Slug != "my_reports" {
		t.Errorf("shelf.Slug = %q, want %q", shelf.Slug, "my_reports")
	}
	if shelf.Privacy != ShelfPrivacyPublic {
		t.Errorf("shelf.Privacy = %q, want %q", shelf.Privacy, ShelfPrivacyPublic)
	}
	if shelf.CreatedAt != 1700000000000 {
		t.Errorf("shelf.CreatedAt = %d, want %d", shelf.CreatedAt, int64(1700000000000))
	}
}

func TestShelvesGetEscapesPathSegment(t *testing.T) {
	var gotRawPath string

	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		// EscapedPath reflects the wire-level, percent-encoded path.
		gotRawPath = r.URL.EscapedPath()
		_, _ = io.WriteString(w, `{"shelf":{"_id":"shelf_1","name":"n","slug":"s","privacy":"private","_creationTime":1}}`)
	})

	if _, err := c.Shelves.Get("my reports"); err != nil {
		t.Fatalf("Get: %v", err)
	}

	if want := routeShelfGet + "/my%20reports"; gotRawPath != want {
		t.Errorf("escaped path = %q, want %q", gotRawPath, want)
	}
}

func TestShelvesGetNotFound(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, `{"error":"shelf not found"}`)
	})

	shelf, err := c.Shelves.Get("missing")
	if shelf != nil {
		t.Errorf("shelf = %v, want nil", shelf)
	}
	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	var apiErr *Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("error is not *Error: %T (%v)", err, err)
	}
	if apiErr.Status != http.StatusNotFound {
		t.Errorf("Status = %d, want %d", apiErr.Status, http.StatusNotFound)
	}
	if apiErr.Message != "shelf not found" {
		t.Errorf("Message = %q, want %q", apiErr.Message, "shelf not found")
	}
}

func TestShelvesCreateDefaultsPrivacy(t *testing.T) {
	var gotBody map[string]any

	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		_, _ = io.WriteString(w, `{"shelfId":"shelf_1","slug":"unnamed"}`)
	})

	if _, err := c.Shelves.Create(ShelfConfig{Name: "Defaults"}); err != nil {
		t.Fatalf("Create: %v", err)
	}

	// Privacy defaults to "private" when empty.
	if gotBody["privacy"] != "private" {
		t.Errorf("privacy = %v, want private", gotBody["privacy"])
	}

	// userIds is omitted when not provided.
	if _, ok := gotBody["userIds"]; ok {
		t.Errorf("body must not contain %q key when unset; body = %v", "userIds", gotBody)
	}
}
