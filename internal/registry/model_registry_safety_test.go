package registry

import (
<<<<<<< HEAD
	"maps"
||||||| fde40c5a0
=======
	"strings"
>>>>>>> sync
	"testing"
	"time"
)

func TestModelRegistryHeaderOverridesAreIsolated(t *testing.T) {
	for _, initial := range []struct {
		name    string
		headers map[string]string
	}{
		{name: "nil"},
		{name: "empty", headers: map[string]string{}},
		{name: "populated", headers: map[string]string{"user-agent": "original"}},
	} {
		for _, source := range []struct {
			name string
			get  func(*ModelRegistry, *ModelInfo) *ModelInfo
		}{
			{"registration input", func(_ *ModelRegistry, input *ModelInfo) *ModelInfo { return input }},
			{"global lookup", func(r *ModelRegistry, _ *ModelInfo) *ModelInfo { return r.GetModelInfo("m1", "") }},
			{"provider lookup", func(r *ModelRegistry, _ *ModelInfo) *ModelInfo { return r.GetModelInfo("m1", "openai") }},
			{"available models", func(r *ModelRegistry, _ *ModelInfo) *ModelInfo { return r.GetAvailableModelInfos()[0] }},
			{"provider models", func(r *ModelRegistry, _ *ModelInfo) *ModelInfo { return r.GetAvailableModelsByProvider("openai")[0] }},
			{"client models", func(r *ModelRegistry, _ *ModelInfo) *ModelInfo { return r.GetModelsForClient("client-1")[0] }},
		} {
			t.Run(initial.name+"/"+source.name, func(t *testing.T) {
				r := newTestModelRegistry()
				input := &ModelInfo{ID: "m1", Config: &ModelConfig{OverrideHeader: maps.Clone(initial.headers)}}
				r.RegisterClient("client-1", "openai", []*ModelInfo{input})

				snapshot := source.get(r, input)
				if snapshot == nil || snapshot.Config == nil {
					t.Fatal("expected model with config")
				}
				if (snapshot.Config.OverrideHeader == nil) != (initial.headers == nil) {
					t.Fatal("snapshot changed nil versus allocated header map")
				}
				if snapshot.Config.OverrideHeader == nil {
					snapshot.Config.OverrideHeader = make(map[string]string)
				}
				snapshot.Config.OverrideHeader["user-agent"] = "local override"

				for _, info := range []*ModelInfo{
					r.GetModelInfo("m1", ""),
					r.GetModelInfo("m1", "openai"),
					r.GetModelsForClient("client-1")[0],
				} {
					if info == nil || info.Config == nil {
						t.Fatal("expected registered model with config")
					}
					if !maps.Equal(info.Config.OverrideHeader, initial.headers) {
						t.Fatalf("registered headers = %#v, want %#v after local mutation", info.Config.OverrideHeader, initial.headers)
					}
				}
			})
		}
	}
}

func TestGetModelInfoReturnsClone(t *testing.T) {
	r := newTestModelRegistry()
	r.RegisterClient("client-1", "gemini", []*ModelInfo{{
		ID:          "m1",
		DisplayName: "Model One",
		Thinking:    &ThinkingSupport{Min: 1, Max: 2, Levels: []string{"low", "high"}, Modes: []string{"ultra"}},
	}})

	first := r.GetModelInfo("m1", "gemini")
	if first == nil {
		t.Fatal("expected model info")
	}
	first.DisplayName = "mutated"
	first.Thinking.Levels[0] = "mutated"
	first.Thinking.Modes[0] = "mutated"

	second := r.GetModelInfo("m1", "gemini")
	if second.DisplayName != "Model One" {
		t.Fatalf("expected cloned display name, got %q", second.DisplayName)
	}
	if second.Thinking.Modes[0] != "ultra" {
		t.Fatalf("expected cloned thinking modes, got %v", second.Thinking.Modes)
	}
	if second.Thinking == nil || len(second.Thinking.Levels) == 0 || second.Thinking.Levels[0] != "low" {
		t.Fatalf("expected cloned thinking levels, got %+v", second.Thinking)
	}
}

func TestGetModelsForClientReturnsClones(t *testing.T) {
	r := newTestModelRegistry()
	r.RegisterClient("client-1", "gemini", []*ModelInfo{{
		ID:          "m1",
		DisplayName: "Model One",
		Thinking:    &ThinkingSupport{Levels: []string{"low", "high"}},
	}})

	first := r.GetModelsForClient("client-1")
	if len(first) != 1 || first[0] == nil {
		t.Fatalf("expected one model, got %+v", first)
	}
	first[0].DisplayName = "mutated"
	first[0].Thinking.Levels[0] = "mutated"

	second := r.GetModelsForClient("client-1")
	if len(second) != 1 || second[0] == nil {
		t.Fatalf("expected one model on second fetch, got %+v", second)
	}
	if second[0].DisplayName != "Model One" {
		t.Fatalf("expected cloned display name, got %q", second[0].DisplayName)
	}
	if second[0].Thinking == nil || len(second[0].Thinking.Levels) == 0 || second[0].Thinking.Levels[0] != "low" {
		t.Fatalf("expected cloned thinking levels, got %+v", second[0].Thinking)
	}
}

func TestGetAvailableModelsByProviderReturnsClones(t *testing.T) {
	r := newTestModelRegistry()
	r.RegisterClient("client-1", "gemini", []*ModelInfo{{
		ID:          "m1",
		DisplayName: "Model One",
		Thinking:    &ThinkingSupport{Levels: []string{"low", "high"}},
	}})

	first := r.GetAvailableModelsByProvider("gemini")
	if len(first) != 1 || first[0] == nil {
		t.Fatalf("expected one model, got %+v", first)
	}
	first[0].DisplayName = "mutated"
	first[0].Thinking.Levels[0] = "mutated"

	second := r.GetAvailableModelsByProvider("gemini")
	if len(second) != 1 || second[0] == nil {
		t.Fatalf("expected one model on second fetch, got %+v", second)
	}
	if second[0].DisplayName != "Model One" {
		t.Fatalf("expected cloned display name, got %q", second[0].DisplayName)
	}
	if second[0].Thinking == nil || len(second[0].Thinking.Levels) == 0 || second[0].Thinking.Levels[0] != "low" {
		t.Fatalf("expected cloned thinking levels, got %+v", second[0].Thinking)
	}
}

func TestCleanupExpiredQuotasInvalidatesAvailableModelsCache(t *testing.T) {
	r := newTestModelRegistry()
	r.RegisterClient("client-1", "openai", []*ModelInfo{{ID: "m1", Created: 1}})
	r.SetModelQuotaExceeded("client-1", "m1")
	if models := r.GetAvailableModels("openai"); len(models) != 1 {
		t.Fatalf("expected cooldown model to remain listed before cleanup, got %d", len(models))
	}

	r.mutex.Lock()
	quotaTime := time.Now().Add(-6 * time.Minute)
	r.models["m1"].QuotaExceededClients["client-1"] = &quotaTime
	r.mutex.Unlock()

	r.CleanupExpiredQuotas()

	if count := r.GetModelCount("m1"); count != 1 {
		t.Fatalf("expected model count 1 after cleanup, got %d", count)
	}
	models := r.GetAvailableModels("openai")
	if len(models) != 1 {
		t.Fatalf("expected model to stay available after cleanup, got %d", len(models))
	}
	if got := models[0]["id"]; got != "m1" {
		t.Fatalf("expected model id m1, got %v", got)
	}
}

func TestGetAvailableModelsReturnsClonedSupportedParameters(t *testing.T) {
	r := newTestModelRegistry()
	r.RegisterClient("client-1", "openai", []*ModelInfo{{
		ID:                  "m1",
		DisplayName:         "Model One",
		SupportedParameters: []string{"temperature", "top_p"},
	}})

	first := r.GetAvailableModels("openai")
	if len(first) != 1 {
		t.Fatalf("expected one model, got %d", len(first))
	}
	params, ok := first[0]["supported_parameters"].([]string)
	if !ok || len(params) != 2 {
		t.Fatalf("expected supported_parameters slice, got %#v", first[0]["supported_parameters"])
	}
	params[0] = "mutated"

	second := r.GetAvailableModels("openai")
	params, ok = second[0]["supported_parameters"].([]string)
	if !ok || len(params) != 2 || params[0] != "temperature" {
		t.Fatalf("expected cloned supported_parameters, got %#v", second[0]["supported_parameters"])
	}
}

func TestGetAvailableModelsIncludesMaxContextLengthOverride(t *testing.T) {
	r := newTestModelRegistry()
	const want = 1048576
	r.RegisterClient("client-1", "openai", []*ModelInfo{{
		ID:               "deepseek-v4-flash",
		ContextLength:    want,
		MaxContextLength: want,
	}})

	models := r.GetAvailableModels("openai")
	if len(models) != 1 {
		t.Fatalf("models length = %d, want 1", len(models))
	}
	if got := models[0]["context_length"]; got != want {
		t.Fatalf("context_length = %#v, want %d", got, want)
	}
	if got := models[0]["max_context_length"]; got != want {
		t.Fatalf("max_context_length = %#v, want %d", got, want)
	}
}

func TestLookupModelInfoReturnsCloneForStaticDefinitions(t *testing.T) {
	first := LookupModelInfo("claude-sonnet-4-6")
	if first == nil || first.Thinking == nil || len(first.Thinking.Levels) == 0 {
		t.Fatalf("expected static model with thinking levels, got %+v", first)
	}
	first.Thinking.Levels[0] = "mutated"

	second := LookupModelInfo("claude-sonnet-4-6")
	if second == nil || second.Thinking == nil || len(second.Thinking.Levels) == 0 || second.Thinking.Levels[0] == "mutated" {
		t.Fatalf("expected static lookup clone, got %+v", second)
	}
}

func TestLookupModelInfoIncludesClaudeSonnet5(t *testing.T) {
	model := LookupModelInfo("claude-sonnet-5")
	if model == nil {
		t.Fatal("expected Claude Sonnet 5 static model")
	}
	if model.Type != "claude" {
		t.Fatalf("Claude Sonnet 5 type = %q, want claude", model.Type)
	}
	if model.ContextLength != 1000000 {
		t.Fatalf("Claude Sonnet 5 context length = %d, want 1000000", model.ContextLength)
	}
	if model.MaxCompletionTokens != 128000 {
		t.Fatalf("Claude Sonnet 5 max completion tokens = %d, want 128000", model.MaxCompletionTokens)
	}
	if model.Thinking == nil || !model.Thinking.ZeroAllowed || !model.Thinking.DynamicAllowed || model.Thinking.Min != 0 || model.Thinking.Max != 0 {
		t.Fatalf("expected Claude Sonnet 5 dynamic level-only thinking with zero allowed, got %+v", model.Thinking)
	}
	expectedLevels := []string{"low", "medium", "high", "xhigh", "max"}
	if len(model.Thinking.Levels) != len(expectedLevels) {
		t.Fatalf("Claude Sonnet 5 thinking levels = %+v, want %+v", model.Thinking.Levels, expectedLevels)
	}
	for i, level := range expectedLevels {
		if model.Thinking.Levels[i] != level {
			t.Fatalf("Claude Sonnet 5 thinking levels = %+v, want %+v", model.Thinking.Levels, expectedLevels)
		}
	}
}
<<<<<<< HEAD

func TestApplyClientModelCapabilities_UpdatesAllViews(t *testing.T) {
	r := newTestModelRegistry()
	r.RegisterClient("ag-client-1", "antigravity", []*ModelInfo{{
		ID:                "gemini-3.1-flash-lite",
		SupportsWebSearch: false,
	}})

	epoch := r.ClientRegistrationEpoch("ag-client-1")
	applied := r.ApplyClientModelCapabilities("ag-client-1", epoch, func(modelID string, info *ModelInfo) {
		if modelID == "gemini-3.1-flash-lite" {
			info.SupportsWebSearch = true
		}
	})
	if !applied {
		t.Fatal("expected capabilities to be applied")
	}

	// 1. Check GetModelsForClient
	clientModels := r.GetModelsForClient("ag-client-1")
	if len(clientModels) != 1 || !clientModels[0].SupportsWebSearch {
		t.Fatalf("GetModelsForClient: expected SupportsWebSearch=true, got %+v", clientModels)
	}

	// 2. Check GetModelInfo (both with provider and global)
	infoByProv := r.GetModelInfo("gemini-3.1-flash-lite", "antigravity")
	if infoByProv == nil || !infoByProv.SupportsWebSearch {
		t.Fatalf("GetModelInfo with provider: expected SupportsWebSearch=true, got %+v", infoByProv)
	}
	infoGlobal := r.GetModelInfo("gemini-3.1-flash-lite", "")
	if infoGlobal == nil || !infoGlobal.SupportsWebSearch {
		t.Fatalf("GetModelInfo global: expected SupportsWebSearch=true, got %+v", infoGlobal)
	}

	// 3. Check GetAvailableModelInfos
	availInfos := r.GetAvailableModelInfos()
	foundAvail := false
	for _, m := range availInfos {
		if m.ID == "gemini-3.1-flash-lite" && m.SupportsWebSearch {
			foundAvail = true
			break
		}
	}
	if !foundAvail {
		t.Fatal("GetAvailableModelInfos: expected gemini-3.1-flash-lite with SupportsWebSearch=true")
	}
}

func TestMultiClientRegistration_PreservesProbedCapabilities(t *testing.T) {
	r := newTestModelRegistry()

	// 1. Client A registers model
	r.RegisterClient("client-A", "antigravity", []*ModelInfo{{
		ID:                "gemini-3.1-flash-lite",
		SupportsWebSearch: false,
	}})

	// A probes successfully -> SupportsWebSearch = true
	epochA := r.ClientRegistrationEpoch("client-A")
	r.ApplyClientModelCapabilities("client-A", epochA, func(modelID string, info *ModelInfo) {
		if modelID == "gemini-3.1-flash-lite" {
			info.SupportsWebSearch = true
		}
	})

	// 2. Client B registers the same model with static info (SupportsWebSearch = false)
	r.RegisterClient("client-B", "antigravity", []*ModelInfo{{
		ID:                "gemini-3.1-flash-lite",
		SupportsWebSearch: false,
	}})

	// Check that global views preserve SupportsWebSearch=true because Client A is still registered and has the capability
	info := r.GetModelInfo("gemini-3.1-flash-lite", "antigravity")
	if info == nil || !info.SupportsWebSearch {
		t.Fatalf("GetModelInfo: expected SupportsWebSearch=true to be preserved after client B registered, got %+v", info)
	}

	avail := r.GetAvailableModelInfos()
	foundSearch := false
	for _, m := range avail {
		if m.ID == "gemini-3.1-flash-lite" && m.SupportsWebSearch {
			foundSearch = true
			break
		}
	}
	if !foundSearch {
		t.Fatal("GetAvailableModelInfos: expected SupportsWebSearch=true to be preserved after client B registered")
	}

	// 3. Client A unregisters -> Now neither client supports web search, so global view should drop it
	r.UnregisterClient("client-A")
	infoAfterA := r.GetModelInfo("gemini-3.1-flash-lite", "antigravity")
	if infoAfterA == nil || infoAfterA.SupportsWebSearch {
		t.Fatalf("GetModelInfo: expected SupportsWebSearch=false after client A unregistered, got %+v", infoAfterA)
	}
}

func TestReRegisterClient_ClearsStaleProbedCapabilitiesWhenNoOtherClientSupports(t *testing.T) {
	r := newTestModelRegistry()

	// 1. Client A registers model and probes successfully (SupportsWebSearch=true)
	r.RegisterClient("client-A", "antigravity", []*ModelInfo{{
		ID:                "gemini-3.1-flash-lite",
		SupportsWebSearch: false,
	}})
	epochA := r.ClientRegistrationEpoch("client-A")
	r.ApplyClientModelCapabilities("client-A", epochA, func(modelID string, info *ModelInfo) {
		if modelID == "gemini-3.1-flash-lite" {
			info.SupportsWebSearch = true
		}
	})

	// 2. Client B registers the same model without web search support
	r.RegisterClient("client-B", "antigravity", []*ModelInfo{{
		ID:                "gemini-3.1-flash-lite",
		SupportsWebSearch: false,
	}})

	// 3. Client A now re-registers with new model definitions where SupportsWebSearch=false
	// (e.g. config reload or model catalog update)
	r.RegisterClient("client-A", "antigravity", []*ModelInfo{{
		ID:                "gemini-3.1-flash-lite",
		SupportsWebSearch: false,
	}})

	// Global view must NOT keep client A's stale pre-re-registration capability snapshot!
	// Since neither A nor B now has SupportsWebSearch=true, the global and provider view must be false.
	info := r.GetModelInfo("gemini-3.1-flash-lite", "antigravity")
	if info == nil || info.SupportsWebSearch {
		t.Fatalf("GetModelInfo: expected SupportsWebSearch=false after client A re-registered with false, got %+v", info)
	}

	avail := r.GetAvailableModelInfos()
	for _, m := range avail {
		if m.ID == "gemini-3.1-flash-lite" && m.SupportsWebSearch {
			t.Fatalf("GetAvailableModelInfos: expected SupportsWebSearch=false on gemini-3.1-flash-lite, got %+v", m)
		}
	}

	clientAModels := r.GetModelsForClient("client-A")
	if len(clientAModels) != 1 || clientAModels[0].SupportsWebSearch {
		t.Fatalf("GetModelsForClient(A): expected SupportsWebSearch=false, got %+v", clientAModels)
	}
}
||||||| fde40c5a0
=======

// The shared registry (router-for-me/models) omits models Antigravity does serve
// and advertises claude-opus-5-5-high / claude-sonnet-5-5-high, which no
// Antigravity account can execute. A periodic refresh used to therefore strand
// requests for those models with "unknown provider for model". These tests pin
// the overrides that keep the catalog honest regardless of what is fetched.
func TestAntigravityCatalogSurvivesRegistryRefresh(t *testing.T) {
	// What the shared registry has advertised at various points: the Claude
	// -5-5 ids no Antigravity account can execute, plus Gemini ids that were
	// live when this test was first written. The shared registry's Gemini
	// section lags upstream (this is the PR #30 premise — it still carries the
	// renamed Gemini 4 ids and the retired 3.6/3.7 Flash tiers), so the ones
	// listed here are treated as "left alone" only where they are not in the
	// unsupported set; the newer dead ids are covered by the dedicated drop
	// test below.
	registry := []*ModelInfo{
		{ID: "claude-opus-5-5-high", OwnedBy: "antigravity", Type: "antigravity"},
		{ID: "claude-sonnet-5-5-high", OwnedBy: "antigravity", Type: "antigravity"},
		{ID: "gemini-3.8-flash-high", OwnedBy: "antigravity", Type: "antigravity"},
		{ID: "gemini-pro-agent", OwnedBy: "antigravity", Type: "antigravity"},
	}

	got := make(map[string]bool)
	rebuilt := upsertModelInfos(dropModelInfos(registry, antigravityUnsupportedModelIDs), antigravityLocalModels...)
	for _, model := range upsertModelInfos(rebuilt, antigravityFlashTierModels()...) {
		got[model.ID] = true
	}

	// Served upstream, dropped by the registry: must be reinstated.
	for _, model := range append(append([]*ModelInfo{}, antigravityLocalModels...), antigravityFlashTierModels()...) {
		if !got[model.ID] {
			t.Errorf("Antigravity model %q is served upstream and must survive a registry refresh", model.ID)
		}
	}
	for _, id := range []string{"claude-opus-5-5-high", "claude-sonnet-5-5-high"} {
		if got[id] {
			t.Errorf("Antigravity model %q is not served upstream and must not be advertised", id)
		}
	}
	for _, id := range []string{"gemini-3.8-flash-high", "gemini-pro-agent"} {
		if !got[id] {
			t.Errorf("registry model %q must be left alone", id)
		}
	}
}

// TestAntigravityUnsupportedModelsAreDroppedFromRegistry proves the newer
// blocklist entries (the renamed Gemini 4 ids and the retired 3.6/3.7 Flash
// tiers) are filtered out of a fetched/shared catalog. The indirect loop in
// TestAntigravityLocalModelsAreComplete only asserts they are absent from the
// published set — it would also pass if a newly-added id were never present in
// getModels().Antigravity to begin with. This test seeds them directly and
// asserts the drop-then-upsert pipeline removes each one.
func TestAntigravityUnsupportedModelsAreDroppedFromRegistry(t *testing.T) {
	registry := make([]*ModelInfo, 0, len(antigravityUnsupportedModelIDs))
	for id := range antigravityUnsupportedModelIDs {
		registry = append(registry, &ModelInfo{ID: id, OwnedBy: "antigravity", Type: "antigravity"})
	}

	got := make(map[string]bool)
	for _, model := range upsertModelInfos(dropModelInfos(registry, antigravityUnsupportedModelIDs), antigravityLocalModels...) {
		got[model.ID] = true
	}

	for id := range antigravityUnsupportedModelIDs {
		if got[id] {
			t.Errorf("unsupported Antigravity model %q must be dropped from a refreshed registry", id)
		}
	}
}

func TestAntigravityFlashTierModelsAreWellFormed(t *testing.T) {
	tiers := antigravityFlashTierModels()
	if len(tiers) != 3 {
		t.Fatalf("expected 1 version x 3 tiers, got %d", len(tiers))
	}

	seen := make(map[string]bool, len(tiers))
	for _, model := range tiers {
		if seen[model.ID] {
			t.Errorf("duplicate generated model id %q", model.ID)
		}
		seen[model.ID] = true

		if !strings.HasPrefix(model.ID, "gemini-3.") || !strings.HasSuffix(model.ID, "-flash-tiered") &&
			!strings.HasSuffix(model.ID, "-flash-low") && !strings.HasSuffix(model.ID, "-flash-medium") {
			t.Errorf("unexpected generated id %q", model.ID)
		}
		if model.OwnedBy != "antigravity" || model.Type != "antigravity" {
			t.Errorf("%q generated as %s/%s, want antigravity/antigravity", model.ID, model.OwnedBy, model.Type)
		}
		if !strings.Contains(model.DisplayName, "(") {
			t.Errorf("%q needs a tier suffix in its display name, got %q", model.ID, model.DisplayName)
		}
		if model.Thinking == nil || len(model.Thinking.Levels) == 0 {
			t.Errorf("%q must advertise thinking levels", model.ID)
		}
		if len(model.SupportedInputModalities) == 0 || len(model.SupportedOutputModalities) == 0 {
			t.Errorf("%q must advertise modalities", model.ID)
		}
		if model.ContextLength != 1048576 || model.MaxCompletionTokens != 65536 {
			t.Errorf("%q has unexpected limits %d/%d", model.ID, model.ContextLength, model.MaxCompletionTokens)
		}
	}
}

// The embedded catalog must already carry every model the overrides reinstate,
// so a build that never reaches the network is not missing them.
func TestAntigravityLocalModelsAreEmbedded(t *testing.T) {
	embedded := make(map[string]bool)
	for _, model := range getModels().Antigravity {
		embedded[model.ID] = true
	}

	for _, model := range append(append([]*ModelInfo{}, antigravityLocalModels...), antigravityFlashTierModels()...) {
		if !embedded[model.ID] {
			t.Errorf("%q is missing from the embedded models.json catalog", model.ID)
		}
	}
}

func TestAntigravityLocalModelsAreComplete(t *testing.T) {
	published := make(map[string]*ModelInfo)
	for _, model := range GetAntigravityModels() {
		published[model.ID] = model
	}

	all := append(append([]*ModelInfo{}, antigravityLocalModels...), antigravityFlashTierModels()...)
	for _, model := range all {
		info, ok := published[model.ID]
		if !ok {
			t.Errorf("%q missing from the Antigravity catalog", model.ID)
			continue
		}
		if info.OwnedBy != "antigravity" || info.Type != "antigravity" {
			t.Errorf("%q published as %s/%s, want antigravity/antigravity", model.ID, info.OwnedBy, info.Type)
		}
		if info.DisplayName == "" {
			t.Errorf("%q has no display name", model.ID)
		}
		if info.ContextLength <= 0 || info.MaxCompletionTokens <= 0 {
			t.Errorf("%q has no usable token limits: %+v", model.ID, info)
		}
		if info.Thinking == nil {
			t.Errorf("%q must advertise thinking support", model.ID)
		}
	}

	for id := range antigravityUnsupportedModelIDs {
		if _, ok := published[id]; ok {
			t.Errorf("%q is not served upstream and must not be published", id)
		}
	}
	for id := range antigravityExcludedModelIDs {
		if _, ok := published[id]; ok {
			t.Errorf("%q is excluded by operator preference and must not be published", id)
		}
	}
}

// The Gemini 2.x Antigravity models are intentionally unpublished. Guard against
// a registry refresh quietly reintroducing them.
func TestAntigravityExcludedModelsStayExcluded(t *testing.T) {
	registry := []*ModelInfo{
		{ID: "gemini-2.5-flash", OwnedBy: "antigravity", Type: "antigravity"},
		{ID: "gemini-2.5-pro", OwnedBy: "antigravity", Type: "antigravity"},
		{ID: "gemini-3.8-flash-high", OwnedBy: "antigravity", Type: "antigravity"},
	}

	got := make(map[string]bool)
	for _, model := range upsertModelInfos(dropModelInfos(dropModelInfos(registry, antigravityUnsupportedModelIDs), antigravityExcludedModelIDs), antigravityLocalModels...) {
		got[model.ID] = true
	}

	for id := range antigravityExcludedModelIDs {
		if got[id] {
			t.Errorf("%q must stay excluded after a registry refresh", id)
		}
	}
	if !got["gemini-3.8-flash-high"] {
		t.Error("filtering must not touch models outside the exclusion lists")
	}
}
>>>>>>> sync
