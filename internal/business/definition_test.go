package business

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validDefJSON() string {
	return `{"name":"expense_claim","fields":[{"name":"amount","type":"number","required":true,"min":0,"max":1000},{"name":"status_note","type":"string","maxLength":80},{"name":"approved","type":"boolean"}],"rules":[{"id":"amount_range","kind":"range","field":"amount"},{"id":"note_len","kind":"max_length","field":"status_note"}],"lifecycle":{"initial":"draft","states":["draft","submitted","paid","rejected"],"transitions":[{"from":"draft","action":"submit","to":"submitted"},{"from":"submitted","action":"pay","to":"paid","guardField":"approved","guardValue":true},{"from":"submitted","action":"reject","to":"rejected"}]}}`
}

func TestParseDefinitionRejectsUnknownAndInvalid(t *testing.T) {
	d, err := ParseDefinition([]byte(validDefJSON()))
	require.NoError(t, err)
	assert.Equal(t, "expense_claim", d.Name)

	for _, raw := range []string{
		`{"name":"x","script":"exec('/bin/sh')","fields":[],"lifecycle":{"initial":"a","states":["a"]}}`,
		`{"name":"x","expr":"1+1","fields":[],"lifecycle":{"initial":"a","states":["a"]}}`,
		validDefJSON() + `{"extra":true}`,
		`null`,
	} {
		_, err := ParseDefinition([]byte(raw))
		require.Error(t, err, "raw=%s", raw)
	}
	_, err = ParseDefinition(make([]byte, MaxJSONBytes+1))
	assert.ErrorIs(t, err, ErrInputTooLarge)

	// invalid rule / lifecycle / guard type
	bad := `{"name":"x","fields":[{"name":"a","type":"string"}],"rules":[{"id":"r1","kind":"range","field":"a"}],"lifecycle":{"initial":"s","states":["s"]}}`
	_, err = ParseDefinition([]byte(bad))
	assert.ErrorIs(t, err, ErrInvalidDefinition)
	badGuard := `{"name":"x","fields":[{"name":"a","type":"number"}],"lifecycle":{"initial":"s","states":["s","t"],"transitions":[{"from":"s","action":"go","to":"t","guardField":"a","guardValue":"not-number"}]}}`
	_, err = ParseDefinition([]byte(badGuard))
	assert.ErrorIs(t, err, ErrInvalidDefinition)
}

func TestValidateRecordResolveAndSimulate(t *testing.T) {
	d, err := ParseDefinition([]byte(validDefJSON()))
	require.NoError(t, err)
	data, err := ParseRecordData([]byte(`{"amount":100,"approved":true}`))
	require.NoError(t, err)
	require.NoError(t, ValidateRecord(d, data))

	_, err = ParseRecordData([]byte(`null`))
	assert.ErrorIs(t, err, ErrInvalidRecord)
	_, err = ParseRecordData(make([]byte, MaxJSONBytes+1))
	assert.ErrorIs(t, err, ErrInputTooLarge)
	_, err = ParseRecordData([]byte(`{"amount":10}{"extra":1}`))
	assert.ErrorIs(t, err, ErrInvalidRecord)
	_, err = ParseRecordData([]byte(`{"amount":100,"script":"evil"}`))
	require.NoError(t, err)
	assert.ErrorIs(t, ValidateRecord(d, map[string]any{"amount": 100, "script": "evil"}), ErrInvalidRecord)
	assert.ErrorIs(t, ValidateRecord(d, map[string]any{"amount": 2000}), ErrInvalidRecord)
	assert.ErrorIs(t, ValidateRecord(d, map[string]any{"amount": "100"}), ErrInvalidRecord)

	next, err := ResolveTransition(d, "draft", "submit", data)
	require.NoError(t, err)
	assert.Equal(t, "submitted", next)
	next, err = ResolveTransition(d, "submitted", "pay", data)
	require.NoError(t, err)
	assert.Equal(t, "paid", next)
	_, err = ResolveTransition(d, "submitted", "pay", map[string]any{"approved": false})
	assert.ErrorIs(t, err, ErrInvalidTransition)
	_, err = ResolveTransition(d, "paid", "submit", data)
	assert.ErrorIs(t, err, ErrInvalidTransition)

	sim, err := Simulate(d, `{"amount":10,"approved":false}`)
	require.NoError(t, err)
	assert.True(t, sim.Valid)
	assert.Equal(t, []string{"draft", "submitted", "paid", "rejected"}, sim.ReachableStates)
	assert.Empty(t, sim.UnreachableStates)
	assert.Equal(t, 1, sim.GuardBlockedTransitions)
	assert.Empty(t, sim.DefinitionErrors)
	assert.Empty(t, sim.RecordErrors)
}
