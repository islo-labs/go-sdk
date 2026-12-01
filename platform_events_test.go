package api_test

import (
	"encoding/json"
	"testing"

	api "github.com/islo-labs/go-sdk"
	"github.com/stretchr/testify/require"
)

func TestPlatformEventSelectorRoundtrip(t *testing.T) {
	event := &api.EventTriggerSectionInput{
		Event:    api.EventTriggerSectionInputEventIsloLineRunFinished,
		Selector: map[string]interface{}{"lines": []string{"ci"}},
	}
	encoded, err := json.Marshal(event)
	require.NoError(t, err)
	require.JSONEq(t, `{"event":"islo.line_run.finished","selector":{"lines":["ci"]}}`, string(encoded))
	var restored api.EventTriggerSectionOutput
	require.NoError(t, json.Unmarshal(encoded, &restored))
	require.Equal(t, api.EventTriggerSectionOutputEventIsloLineRunFinished, restored.Event)
	require.Equal(t, []interface{}{"ci"}, restored.Selector["lines"])
	require.Empty(t, restored.Lines)
}

func TestDescendingSortWireValueSurvivesRegeneration(t *testing.T) {
	value, err := api.NewListFactoryKnowledgeRequestSortFromString("-updated_at")
	require.NoError(t, err)
	require.Equal(t, "-updated_at", string(value))
}
