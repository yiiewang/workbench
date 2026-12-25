package config

import "time"

// PetReactionConfig 收件箱/桌宠反应生成配置。
type PetReactionConfig struct {
	Enabled        *bool `yaml:"enabled"`
	WebSearch      *bool `yaml:"web_search"`
	Thinking       *bool `yaml:"thinking"`
	MaxRounds      int   `yaml:"max_rounds"`
	TimeoutSeconds int   `yaml:"timeout_seconds"`
}

func (c PetReactionConfig) IsEnabled() bool    { return c.Enabled == nil || *c.Enabled }
func (c PetReactionConfig) UseWebSearch() bool { return c.WebSearch == nil || *c.WebSearch }
func (c PetReactionConfig) UseThinking() bool  { return c.Thinking == nil || *c.Thinking }
func (c PetReactionConfig) Rounds(fallback int) int {
	if c.MaxRounds > 0 {
		return c.MaxRounds
	}
	return fallback
}
func (c PetReactionConfig) TimeoutSecondsOr(fallback int) int {
	if c.TimeoutSeconds > 0 {
		return c.TimeoutSeconds
	}
	return fallback
}

// PetAttentionConfig 主动关注与工作记忆配置。
type PetAttentionConfig struct {
	Enabled                 *bool `yaml:"enabled"`
	EvaluateIntervalSeconds int   `yaml:"evaluate_interval_seconds"`
	MinDwellSeconds         int   `yaml:"min_dwell_seconds"`
	WorkingTTLMinutes       int   `yaml:"working_ttl_minutes"`
	MaxRecentCount          int   `yaml:"max_recent"`
	OrganizeIntervalSeconds int   `yaml:"organize_interval_seconds"`
	MaxEvalsPerHourCap      int   `yaml:"max_evals_per_hour"`
}

func (c PetAttentionConfig) IsEnabled() bool { return c.Enabled == nil || *c.Enabled }
func (c PetAttentionConfig) EvaluateInterval() time.Duration {
	if c.EvaluateIntervalSeconds > 0 {
		return time.Duration(c.EvaluateIntervalSeconds) * time.Second
	}
	return 3 * time.Minute
}
func (c PetAttentionConfig) MinDwell() time.Duration {
	if c.MinDwellSeconds > 0 {
		return time.Duration(c.MinDwellSeconds) * time.Second
	}
	return 30 * time.Second
}
func (c PetAttentionConfig) WorkingTTL() time.Duration {
	if c.WorkingTTLMinutes > 0 {
		return time.Duration(c.WorkingTTLMinutes) * time.Minute
	}
	return 30 * time.Minute
}
func (c PetAttentionConfig) MaxRecent() int {
	if c.MaxRecentCount > 0 {
		return c.MaxRecentCount
	}
	return 20
}
func (c PetAttentionConfig) OrganizeInterval() time.Duration {
	if c.OrganizeIntervalSeconds > 0 {
		return time.Duration(c.OrganizeIntervalSeconds) * time.Second
	}
	return 10 * time.Minute
}
func (c PetAttentionConfig) MaxEvalsPerHour() int {
	if c.MaxEvalsPerHourCap > 0 {
		return c.MaxEvalsPerHourCap
	}
	return 20
}
