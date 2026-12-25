package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestPetConfigDefaults(t *testing.T) {
	cfg := DefaultConfig()
	pr := cfg.AI.PetReaction
	assert.True(t, pr.IsEnabled())
	assert.True(t, pr.UseWebSearch())
	assert.True(t, pr.UseThinking())
	assert.Equal(t, 2, pr.Rounds(2))
	assert.Equal(t, 30, pr.TimeoutSecondsOr(30))

	pa := cfg.AI.PetAttention
	assert.True(t, pa.IsEnabled())
	assert.Equal(t, 180*time.Second, pa.EvaluateInterval())
	assert.Equal(t, 30*time.Second, pa.MinDwell())
	assert.Equal(t, 30*time.Minute, pa.WorkingTTL())
	assert.Equal(t, 20, pa.MaxRecent())
	assert.Equal(t, 600*time.Second, pa.OrganizeInterval())
	assert.Equal(t, 20, pa.MaxEvalsPerHour())
}

func TestPetConfigMergeOverride(t *testing.T) {
	off := false
	dst := DefaultConfig()
	src := &Config{AI: AIConfig{
		PetReaction:  PetReactionConfig{Enabled: &off, MaxRounds: 4, TimeoutSeconds: 10},
		PetAttention: PetAttentionConfig{Enabled: &off, EvaluateIntervalSeconds: 60, MaxRecentCount: 8, MaxEvalsPerHourCap: 5},
	}}
	mergeConfig(dst, src)
	assert.False(t, dst.AI.PetReaction.IsEnabled())
	assert.True(t, dst.AI.PetReaction.UseWebSearch())
	assert.Equal(t, 4, dst.AI.PetReaction.Rounds(2))
	assert.Equal(t, 10, dst.AI.PetReaction.TimeoutSecondsOr(30))
	assert.False(t, dst.AI.PetAttention.IsEnabled())
	assert.Equal(t, 60*time.Second, dst.AI.PetAttention.EvaluateInterval())
	assert.Equal(t, 8, dst.AI.PetAttention.MaxRecent())
	assert.Equal(t, 5, dst.AI.PetAttention.MaxEvalsPerHour())
}
