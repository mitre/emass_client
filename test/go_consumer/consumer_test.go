// Package consumer_test drives the generated eMASS client over a local HTTP
// server. The generated module carries no tests of its own, and `go build` and
// `go vet` cannot see what the client puts on the wire; these can.
package consumer_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	emass "github.com/mitre/emass_client/src/go_client/v3"
)

const (
	apiKey  = "api-key-for-tests-only" //nolint:gosec // a test literal, not a credential
	userUID = "UID.TEST.1"
	system  = int64(123)
)

type recorded struct {
	method string
	path   string
	query  string
	header http.Header
	body   []byte
}

// serve returns a client pointed at a server that records each request and
// answers with the given status and body.
func serve(t *testing.T, status int, contentType, body string) (*emass.APIClient, *[]recorded) {
	t.Helper()
	var got []recorded
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("reading the request body: %v", err)
		}
		got = append(got, recorded{r.Method, r.URL.Path, r.URL.RawQuery, r.Header.Clone(), raw})
		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)

	cfg := emass.NewConfiguration()
	cfg.Servers = emass.ServerConfigurations{{URL: srv.URL}}
	return emass.NewAPIClient(cfg), &got
}

// auth supplies the two keys eMASS requires the way a caller must: through the
// context, since the generated client reads them from nowhere else.
func auth(t *testing.T) context.Context {
	t.Helper()
	return context.WithValue(context.Background(), emass.ContextAPIKeys, map[string]emass.APIKey{
		"apiKey": {Key: apiKey},
		"userId": {Key: userUID},
	})
}

// Both keys go on every write. eMASS requires api-key on all calls and user-uid
// on every POST, PUT and DELETE, so sending one without the other is a 403 a
// consumer would have to debug from the wire.
func TestAuthHeadersAreBothSent(t *testing.T) {
	client, got := serve(t, http.StatusOK, "application/json", `{"meta":{"code":200}}`)

	_, _, err := client.POAMAPI.UpdatePoamBySystemId(auth(t), system).
		PoamRequestPutBodyItem([]emass.PoamRequestPutBodyItem{{}}).Execute()
	if err != nil {
		t.Fatalf("the call failed: %v", err)
	}
	if len(*got) != 1 {
		t.Fatalf("got %d requests, want 1", len(*got))
	}
	if h := (*got)[0].header.Get("api-key"); h != apiKey {
		t.Errorf("api-key header = %q, want %q", h, apiKey)
	}
	if h := (*got)[0].header.Get("user-uid"); h != userUID {
		t.Errorf("user-uid header = %q, want %q", h, userUID)
	}
}

// The POA&M update body composes five schemas with allOf. While the generator
// kept only the first of them, the typed parameter could carry poamId and
// displayPoamId and nothing else — no status, no description, no milestone —
// so this is the test that fails if that regression returns.
func TestComposedUpdateBodyCarriesEveryAllOfMember(t *testing.T) {
	client, got := serve(t, http.StatusOK, "application/json", `{"meta":{"code":200}}`)

	item := emass.PoamRequestPutBodyItem{}
	item.SetPoamId(45)
	item.SetDisplayPoamId(100045)          // PoamIds
	item.SetStatus("Ongoing")              // PoamRequiredFields
	item.SetVulnerabilityDescription("vd") // PoamRequiredFields
	item.SetComments("a comment")          // PoamConditionalFields
	item.SetExternalUid("ext-1")           // PoamOptionalFields
	item.SetSeverity("CAT II")             // PoamOptionalFields

	_, _, err := client.POAMAPI.UpdatePoamBySystemId(auth(t), system).
		PoamRequestPutBodyItem([]emass.PoamRequestPutBodyItem{item}).Execute()
	if err != nil {
		t.Fatalf("the call failed: %v", err)
	}

	var sent []map[string]any
	if err := json.Unmarshal((*got)[0].body, &sent); err != nil {
		t.Fatalf("the body was not a JSON array: %v (%s)", err, (*got)[0].body)
	}
	if len(sent) != 1 {
		t.Fatalf("sent %d items, want 1", len(sent))
	}
	for field, want := range map[string]any{
		"poamId":                   float64(45),
		"displayPoamId":            float64(100045),
		"status":                   "Ongoing",
		"vulnerabilityDescription": "vd",
		"comments":                 "a comment",
		"externalUid":              "ext-1",
		"severity":                 "CAT II",
	} {
		if sent[0][field] != want {
			t.Errorf("body[%q] = %v, want %v", field, sent[0][field], want)
		}
	}
}

// Dates are Unix seconds. Typed as int32 they stop decoding on 2038-01-19,
// and the failure is total: the whole response is rejected, not the one field.
func TestDatesDecodePast2038(t *testing.T) {
	const past2038 = int64(2147483648) // 2038-01-19T03:14:08Z, one second over
	client, _ := serve(t, http.StatusOK, "application/json",
		`{"data":{"systemId":123,"authorizationDate":2147483648}}`)

	out, _, err := client.SystemsAPI.GetSystem(auth(t), system).Execute()
	if err != nil {
		t.Fatalf("a response carrying a date past 2038 failed to decode: %v", err)
	}
	if out.Data == nil {
		t.Fatal("the response decoded with no system in it")
	}
	if got := out.Data.GetAuthorizationDate(); got != past2038 {
		t.Errorf("authorizationDate = %d, want %d", got, past2038)
	}
}

// An artifact export is bytes, not JSON. The generated client writes them to a
// temporary file and hands back the open file.
func TestBinaryDownloadReturnsTheBytes(t *testing.T) {
	const zip = "PK\x03\x04not-really-a-zip"
	client, got := serve(t, http.StatusOK, "application/octet-stream", zip)

	file, _, err := client.ArtifactsExportAPI.GetSystemArtifactsExport(auth(t), system).
		Filename("evidence.zip").Execute()
	if err != nil {
		t.Fatalf("the export failed: %v", err)
	}
	if file == nil {
		t.Fatal("the export returned no file")
	}
	t.Cleanup(func() { _ = os.Remove(file.Name()) })

	if q := (*got)[0].query; q == "" {
		t.Error("the filename was not sent as a query parameter")
	}
	raw, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatalf("reading the downloaded file: %v", err)
	}
	if string(raw) != zip {
		t.Errorf("downloaded %q, want %q", raw, zip)
	}
}

// A query parameter the caller never set must not be sent. The generator's
// stock template sends the specification's `default:` instead, which made a
// bare GetSystems ask for registrationType=regular and reportsForScorecard=true
// and GetSystemControls ask for acronyms=PM-6 — one control rather than all of
// them, because that parameter's example value is declared as a default. The
// other three eMASS clients send a parameter only when the caller sets one.
func TestUnsetQueryParametersAreNotSent(t *testing.T) {
	t.Run("a bare systems listing is unfiltered", func(t *testing.T) {
		client, got := serve(t, http.StatusOK, "application/json", `{"data":[]}`)
		if _, _, err := client.SystemsAPI.GetSystems(auth(t)).Execute(); err != nil {
			t.Fatalf("the call failed: %v", err)
		}
		if q := (*got)[0].query; q != "" {
			t.Errorf("sent query %q, want none", q)
		}
	})

	t.Run("a bare control listing asks for every control", func(t *testing.T) {
		client, got := serve(t, http.StatusOK, "application/json", `{"data":[]}`)
		if _, _, err := client.ControlsAPI.GetSystemControls(auth(t), system).Execute(); err != nil {
			t.Fatalf("the call failed: %v", err)
		}
		if q := (*got)[0].query; q != "" {
			t.Errorf("sent query %q, want none: a default would narrow the result", q)
		}
	})

	t.Run("a parameter the caller does set is still sent", func(t *testing.T) {
		client, got := serve(t, http.StatusOK, "application/json", `{"data":[]}`)
		if _, _, err := client.ControlsAPI.GetSystemControls(auth(t), system).
			Acronyms("AC-1").Execute(); err != nil {
			t.Fatalf("the call failed: %v", err)
		}
		if q := (*got)[0].query; q != "acronyms=AC-1" {
			t.Errorf("sent query %q, want acronyms=AC-1", q)
		}
	})
}

// A redirect to another host must not take the credentials with it. Go copies
// headers the caller set onto a redirected request, so with the stock default
// an instance address that points at a redirector hands api-key and user-uid
// to wherever it points.
func TestCredentialsDoNotFollowACrossHostRedirect(t *testing.T) {
	var second []recorded
	elsewhere := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		second = append(second, recorded{r.Method, r.URL.Path, r.URL.RawQuery, r.Header.Clone(), nil})
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":[]}`)
	}))
	t.Cleanup(elsewhere.Close)

	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, elsewhere.URL+r.URL.Path, http.StatusFound)
	}))
	t.Cleanup(redirector.Close)

	cfg := emass.NewConfiguration()
	cfg.Servers = emass.ServerConfigurations{{URL: redirector.URL}}
	client := emass.NewAPIClient(cfg)

	_, _, err := client.POAMAPI.GetSystemPoams(auth(t), system).Execute()
	if err == nil {
		t.Fatal("the redirect was followed; it must fail instead")
	}
	if !errors.Is(err, emass.ErrCrossHostRedirect) {
		t.Errorf("error = %v, want one wrapping ErrCrossHostRedirect", err)
	}
	for _, r := range second {
		t.Errorf("the second host was contacted: %s %s api-key=%q user-uid=%q",
			r.method, r.path, r.header.Get("api-key"), r.header.Get("user-uid"))
	}
}

// A redirect within the same host is followed, so a deployment behind a proxy
// that normalizes a path still works.
func TestSameHostRedirectIsFollowed(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits == 1 {
			http.Redirect(w, r, r.URL.Path+"/", http.StatusFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":[]}`)
	}))
	t.Cleanup(srv.Close)

	cfg := emass.NewConfiguration()
	cfg.Servers = emass.ServerConfigurations{{URL: srv.URL}}
	if _, _, err := emass.NewAPIClient(cfg).POAMAPI.GetSystemPoams(auth(t), system).Execute(); err != nil {
		t.Fatalf("a same-host redirect must be followed: %v", err)
	}
	if hits != 2 {
		t.Errorf("server saw %d requests, want 2 (the redirect and the follow)", hits)
	}
}

// A caller that supplies its own HTTP client -- which every caller using a
// client certificate must -- replaces the default and its redirect guard with
// it. The guard is exported so that client can carry it too; this is the
// arrangement the README's client-certificate example shows.
func TestCallerSuppliedClientCanKeepTheRedirectGuard(t *testing.T) {
	var second []recorded
	elsewhere := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		second = append(second, recorded{r.Method, r.URL.Path, r.URL.RawQuery, r.Header.Clone(), nil})
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"data":[]}`)
	}))
	t.Cleanup(elsewhere.Close)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, elsewhere.URL+r.URL.Path, http.StatusFound)
	}))
	t.Cleanup(srv.Close)

	cfg := emass.NewConfiguration()
	cfg.Servers = emass.ServerConfigurations{{URL: srv.URL}}
	cfg.HTTPClient = &http.Client{
		Transport:     &http.Transport{},
		CheckRedirect: emass.RefuseCrossHostRedirect,
	}

	_, _, err := emass.NewAPIClient(cfg).POAMAPI.GetSystemPoams(auth(t), system).Execute()
	if !errors.Is(err, emass.ErrCrossHostRedirect) {
		t.Errorf("error = %v, want one wrapping ErrCrossHostRedirect", err)
	}
	if len(second) != 0 {
		t.Errorf("the second host was contacted: api-key=%q user-uid=%q",
			second[0].header.Get("api-key"), second[0].header.Get("user-uid"))
	}
}

// A request body whose array items were declared inline is typed. The generator
// could not extract a model from those items, so it gave Go an untyped
// []interface{} and gave the Python client an import of a model that does not
// exist. Each is now a named component schema, as the allOf bodies are.
func TestInlineArrayItemBodyIsTyped(t *testing.T) {
	client, got := serve(t, http.StatusOK, "application/json", `{"meta":{"code":200},"data":[]}`)

	// controlAcronym is required by the specification, so the generated
	// constructor takes it as an argument rather than leaving it optional.
	item := emass.NewCacRequestPostBodyItem("AC-3")
	item.SetComments("approved")
	_, _, err := client.CACAPI.AddSystemCac(auth(t), system).
		CacRequestPostBodyItem([]emass.CacRequestPostBodyItem{*item}).Execute()
	if err != nil {
		t.Fatalf("the call failed: %v", err)
	}

	var sent []map[string]any
	if err := json.Unmarshal((*got)[0].body, &sent); err != nil {
		t.Fatalf("the body was not a JSON array: %v (%s)", err, (*got)[0].body)
	}
	if len(sent) != 1 || sent[0]["controlAcronym"] != "AC-3" || sent[0]["comments"] != "approved" {
		t.Errorf("sent %s, want one item with controlAcronym AC-3 and comments approved", (*got)[0].body)
	}
}

// captureLog sends the standard logger, which the client's debug output uses,
// to a buffer for the length of the test.
func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var logged bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(previous) })
	return &logged
}

// Debug logging dumps each request. The dump must not carry the two keys, and
// taking it must not change what is sent.
func TestDebugLogDoesNotCarryTheCredentials(t *testing.T) {
	client, got := serve(t, http.StatusOK, "application/json", `{"meta":{"code":200},"data":[]}`)
	client.GetConfig().Debug = true

	logged := captureLog(t)

	item := emass.NewCacRequestPostBodyItem("AC-3")
	_, _, err := client.CACAPI.AddSystemCac(auth(t), system).
		CacRequestPostBodyItem([]emass.CacRequestPostBodyItem{*item}).Execute()
	if err != nil {
		t.Fatalf("the call failed: %v", err)
	}

	dump := logged.String()
	if !strings.Contains(dump, "POST /api/systems/123/approval/cac") {
		t.Fatalf("the request was not logged: %q", dump)
	}
	for name, secret := range map[string]string{"api-key": apiKey, "user-uid": userUID} {
		if strings.Contains(dump, secret) {
			t.Errorf("the debug log contains the %s value", name)
		}
		if !strings.Contains(dump, name+": REDACTED") {
			t.Errorf("the debug log does not show %s as redacted: %q", name, dump)
		}
	}
	if !strings.Contains(dump, `"controlAcronym":"AC-3"`) {
		t.Errorf("the debug log lost the request body: %q", dump)
	}

	sent := (*got)[0]
	if sent.header.Get("api-key") != apiKey || sent.header.Get("user-uid") != userUID {
		t.Errorf("the server received api-key %q and user-uid %q, want the real values",
			sent.header.Get("api-key"), sent.header.Get("user-uid"))
	}
	if !strings.Contains(string(sent.body), `"controlAcronym":"AC-3"`) {
		t.Errorf("the server received body %q, want the CAC item", sent.body)
	}
}

// A caller can add the standard credential headers through DefaultHeader, for
// a proxy or a gateway in front of eMASS. Those values stay out of the debug
// log as well, while a header that is not a credential is logged as it is.
func TestDebugLogDoesNotCarryStandardCredentialHeaders(t *testing.T) {
	client, got := serve(t, http.StatusOK, "application/json", `{"meta":{"code":200},"data":[]}`)
	cfg := client.GetConfig()
	cfg.Debug = true
	secrets := map[string]string{
		"Authorization":       "Bearer token-for-tests-only",
		"Proxy-Authorization": "Basic proxy-for-tests-only",
		"Cookie":              "session=cookie-for-tests-only",
	}
	for name, value := range secrets {
		cfg.AddDefaultHeader(name, value)
	}
	cfg.AddDefaultHeader("X-Request-Source", "consumer-test")
	logged := captureLog(t)

	// A GET, so this also covers dumping a request that has no body.
	if _, _, err := client.SystemsAPI.GetSystems(auth(t)).Execute(); err != nil {
		t.Fatalf("the call failed: %v", err)
	}

	dump := logged.String()
	if !strings.Contains(dump, "GET /api/systems") {
		t.Fatalf("the request was not logged: %q", dump)
	}
	for name, value := range secrets {
		if strings.Contains(dump, value) {
			t.Errorf("the debug log contains the %s value", name)
		}
		if !strings.Contains(dump, name+": REDACTED") {
			t.Errorf("the debug log does not show %s as redacted: %q", name, dump)
		}
		if h := (*got)[0].header.Get(name); h != value {
			t.Errorf("the server received %s %q, want %q", name, h, value)
		}
	}
	if !strings.Contains(dump, "X-Request-Source: consumer-test") {
		t.Errorf("the debug log redacted a header that is not a credential: %q", dump)
	}
}
