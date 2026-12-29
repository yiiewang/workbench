package builder

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeGen struct {
	replies []string
	err     error
	calls   int
	users   []string
}

func (f *fakeGen) Generate(_ context.Context, _, user string) (string, error) {
	f.calls++
	f.users = append(f.users, user)
	if f.err != nil {
		return "", f.err
	}
	i := f.calls - 1
	if i >= len(f.replies) {
		i = len(f.replies) - 1
	}
	return f.replies[i], nil
}

const validReply = "```json\n" + exampleDefinition + "\n```"

func TestBuildFirstAttemptSucceeds(t *testing.T) {
	gen := &fakeGen{replies: []string{validReply}}
	res, err := New(gen, true).Build(context.Background(), Request{Requirement: "报销单"})
	require.NoError(t, err)
	assert.Equal(t, 1, gen.calls)
	assert.Equal(t, "expense_claim", res.Definition.Name)
	assert.Equal(t, exampleDefinition, res.RawJSON)
	assert.Equal(t, []Attempt{{N: 1}}, res.Attempts)
}

func TestBuildRepairsInvalidReply(t *testing.T) {
	bad := `{"name":"x","script":"exec('/bin/sh')","lifecycle":{"initial":"a","states":["a"]}}`
	gen := &fakeGen{replies: []string{bad, validReply}}
	res, err := New(gen, true).Build(context.Background(), Request{Requirement: "报销单"})
	require.NoError(t, err)
	assert.Equal(t, 2, gen.calls)
	require.Len(t, res.Attempts, 2)
	assert.NotEmpty(t, res.Attempts[0].Error)
	assert.Empty(t, res.Attempts[1].Error)
	assert.Contains(t, gen.users[1], bad)
	assert.Contains(t, gen.users[1], res.Attempts[0].Error)
}

func TestBuildExhaustsAttempts(t *testing.T) {
	gen := &fakeGen{replies: []string{`{"name":"x","fields":[{"name":"a","type":"money"}],"lifecycle":{"initial":"s","states":["s"]}}`}}
	res, err := New(gen, true).Build(context.Background(), Request{Requirement: "x"})
	assert.ErrorIs(t, err, ErrNoValidDraft)
	assert.Equal(t, MaxAttempts, gen.calls)
	assert.Len(t, res.Attempts, MaxAttempts)
	assert.Empty(t, res.RawJSON)
}

func TestBuildRejectsUnsafeReplies(t *testing.T) {
	for _, reply := range []string{
		`{"name":"x","expr":"1+1","lifecycle":{"initial":"a","states":["a"]}}`,
		`{"name":"x","code":"rm -rf /","lifecycle":{"initial":"a","states":["a"]}}`,
		exampleDefinition + `{"extra":true}`,
		"{" + strings.Repeat(" ", MaxReplyBytes) + "}",
		"not json",
	} {
		gen := &fakeGen{replies: []string{reply}}
		res, err := New(gen, true).Build(context.Background(), Request{Requirement: "x"})
		assert.ErrorIs(t, err, ErrNoValidDraft, "reply prefix=%.40q", reply)
		assert.Empty(t, res.RawJSON)
	}
}

func TestBuildGeneratorErrorNotRetriedNorLeaked(t *testing.T) {
	gen := &fakeGen{err: errors.New("upstream 500: secret-token-xyz")}
	_, err := New(gen, true).Build(context.Background(), Request{Requirement: "x"})
	assert.ErrorIs(t, err, ErrGenerate)
	assert.NotContains(t, err.Error(), "secret-token-xyz")
	assert.Equal(t, 1, gen.calls)
}

func TestBuildContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	gen := &fakeGen{err: errors.New("request aborted")}
	_, err := New(gen, true).Build(ctx, Request{Requirement: "x"})
	assert.ErrorIs(t, err, context.Canceled)
}

func TestBuildInvalidInputAndDisabled(t *testing.T) {
	gen := &fakeGen{replies: []string{validReply}}
	b := New(gen, true)
	for _, req := range []string{"", "   ", strings.Repeat("字", MaxPromptRunes+1)} {
		_, err := b.Build(context.Background(), Request{Requirement: req})
		assert.ErrorIs(t, err, ErrInvalidInput)
	}
	assert.Equal(t, 0, gen.calls)

	var nilBuilder *Builder
	assert.False(t, nilBuilder.Enabled())
	_, err := nilBuilder.Build(context.Background(), Request{Requirement: "x"})
	assert.ErrorIs(t, err, ErrDisabled)
	_, err = New(gen, false).Build(context.Background(), Request{Requirement: "x"})
	assert.ErrorIs(t, err, ErrDisabled)
	_, err = New(nil, true).Build(context.Background(), Request{Requirement: "x"})
	assert.ErrorIs(t, err, ErrDisabled)
	assert.Equal(t, 0, gen.calls)
}
