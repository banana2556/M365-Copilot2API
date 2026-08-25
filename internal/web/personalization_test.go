package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"m365-copilot2api/internal/auth"
)

func TestSetPersonalizationMemoryBuildsDisableRequest(t *testing.T) {
	var gotMethod, gotPath, gotAuth, gotAnchor, gotScenario string
	var gotBody map[string]any
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.RequestURI()
		gotAuth = r.Header.Get("Authorization")
		gotAnchor = r.Header.Get("X-AnchorMailbox")
		gotScenario = r.Header.Get("X-Scenario")
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatal(err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"result":{"value":"Success"}}`))
	}))
	defer ts.Close()

	oldEndpoint := personalizationUserFlagsEndpoint
	oldClient := personalizationHTTPClient
	personalizationUserFlagsEndpoint = ts.URL + "/m365Copilot/PersonalizationUserFlags?variants=feature.EnablePersonalization"
	personalizationHTTPClient = ts.Client()
	defer func() {
		personalizationUserFlagsEndpoint = oldEndpoint
		personalizationHTTPClient = oldClient
	}()

	acc := auth.AccountToken{AccessToken: "token", OID: "oid", TID: "tid"}
	if err := setPersonalizationMemory(context.Background(), acc, false); err != nil {
		t.Fatal(err)
	}
	if gotMethod != http.MethodPost {
		t.Fatalf("method=%s", gotMethod)
	}
	if gotPath != "/m365Copilot/PersonalizationUserFlags?variants=feature.EnablePersonalization" {
		t.Fatalf("path=%s", gotPath)
	}
	if gotAuth != "Bearer token" {
		t.Fatalf("authorization=%q", gotAuth)
	}
	if gotAnchor != "Oid:oid@tid" {
		t.Fatalf("anchor=%q", gotAnchor)
	}
	if gotScenario != "OfficeWebIncludedCopilot" {
		t.Fatalf("scenario=%q", gotScenario)
	}
	if enabled, ok := gotBody["isMemoryEnabled"].(bool); !ok || enabled {
		t.Fatalf("body=%#v", gotBody)
	}
}

func TestReadPersonalizationFlags(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"isMemoryEnabled":false,"isInsightsFromConversationHistoryEnabled":false,"result":{"value":"Success"}}`))
	}))
	defer ts.Close()

	oldEndpoint := personalizationUserFlagsEndpoint
	oldClient := personalizationHTTPClient
	personalizationUserFlagsEndpoint = ts.URL
	personalizationHTTPClient = ts.Client()
	defer func() {
		personalizationUserFlagsEndpoint = oldEndpoint
		personalizationHTTPClient = oldClient
	}()

	flags, err := readPersonalizationFlags(context.Background(), auth.AccountToken{AccessToken: "token", OID: "oid", TID: "tid"})
	if err != nil {
		t.Fatal(err)
	}
	if flags.IsMemoryEnabled || flags.IsInsightsFromConversationHistoryEnabled {
		t.Fatalf("flags=%#v", flags)
	}
}
