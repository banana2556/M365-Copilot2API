package web

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"m365-copilot2api/internal/auth"
	"m365-copilot2api/internal/outbound"

	"github.com/google/uuid"
)

var personalizationUserFlagsEndpoint = "https://substrate.office.com/m365Copilot/PersonalizationUserFlags?variants=feature.EnablePersonalization"
var personalizationHTTPClient = outbound.HTTPClient()

type personalizationFlags struct {
	IsMemoryEnabled                          bool `json:"isMemoryEnabled"`
	IsCustomInstructionEnabled               bool `json:"isCustomInstructionEnabled"`
	IsPersonalizationEnabledByTenant         bool `json:"isPersonalizationEnabledByTenant"`
	IsInsightsFromConversationHistoryEnabled bool `json:"isInsightsFromConversationHistoryEnabled"`
}

func newPersonalizationRequest(ctx context.Context, method string, acc auth.AccountToken, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, personalizationUserFlagsEndpoint, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Language", "en-us")
	req.Header.Set("Authorization", "Bearer "+acc.AccessToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://m365.cloud.microsoft")
	req.Header.Set("Referer", "https://m365.cloud.microsoft/")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/151 Safari/537.36")
	req.Header.Set("X-AnchorMailbox", fmt.Sprintf("Oid:%s@%s", acc.OID, acc.TID))
	req.Header.Set("X-ClientRequestId", uuid.NewString())
	req.Header.Set("X-RoutingParameter-SessionKey", acc.OID)
	req.Header.Set("X-Scenario", "OfficeWebIncludedCopilot")
	return req, nil
}

func doPersonalizationRequest(req *http.Request, out any) error {
	resp, err := personalizationHTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("personalization endpoint returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	if out != nil && len(body) > 0 {
		if err := json.Unmarshal(body, out); err != nil {
			return fmt.Errorf("parse personalization response: %w", err)
		}
	}
	return nil
}

func setPersonalizationMemory(ctx context.Context, acc auth.AccountToken, enabled bool) error {
	payload, _ := json.Marshal(map[string]bool{"isMemoryEnabled": enabled})
	req, err := newPersonalizationRequest(ctx, http.MethodPost, acc, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	return doPersonalizationRequest(req, nil)
}

func readPersonalizationFlags(ctx context.Context, acc auth.AccountToken) (personalizationFlags, error) {
	req, err := newPersonalizationRequest(ctx, http.MethodGet, acc, nil)
	if err != nil {
		return personalizationFlags{}, err
	}
	var flags personalizationFlags
	if err := doPersonalizationRequest(req, &flags); err != nil {
		return personalizationFlags{}, err
	}
	return flags, nil
}

func disableAndVerifyMemory(ctx context.Context, acc auth.AccountToken) (personalizationFlags, error) {
	if err := setPersonalizationMemory(ctx, acc, false); err != nil {
		return personalizationFlags{}, err
	}
	flags, err := readPersonalizationFlags(ctx, acc)
	if err != nil {
		return personalizationFlags{}, err
	}
	if flags.IsMemoryEnabled || flags.IsInsightsFromConversationHistoryEnabled {
		return flags, fmt.Errorf("memory disable did not take effect")
	}
	return flags, nil
}
