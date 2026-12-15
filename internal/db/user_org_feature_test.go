package db

import "testing"

// task_email 默认开启；显式关闭或成员关系非 active 时所有功能不可用。
func TestUserOrgFeatureTaskEmail(t *testing.T) {
	t.Parallel()
	d := newTestDB(t)

	org, _ := d.EnsureOrg(ctx(), "org")
	uid, _ := d.UpsertUser(ctx(), org, "alice", "h1", RoleIDUser)
	if err := d.AddUserOrg(ctx(), uid, org, RoleMember); err != nil {
		t.Fatal(err)
	}

	if ok, err := d.UserHasFeature(ctx(), uid, org, FeatureTaskEmail); err != nil || !ok {
		t.Fatalf("default enabled: ok=%v err=%v", ok, err)
	}
	features, err := d.ListUserOrgFeatures(ctx(), uid, org)
	if err != nil {
		t.Fatal(err)
	}
	if !contains(features, FeatureTaskEmail) {
		t.Fatalf("features = %v, missing %s", features, FeatureTaskEmail)
	}

	if err := d.UpsertUserOrgFeature(ctx(), uid, org, FeatureTaskEmail, false); err != nil {
		t.Fatal(err)
	}
	if ok, _ := d.UserHasFeature(ctx(), uid, org, FeatureTaskEmail); ok {
		t.Fatal("disabled task_email should be false")
	}

	// 重新开启但关系 disabled：所有功能不可用
	if err := d.UpsertUserOrgFeature(ctx(), uid, org, FeatureTaskEmail, true); err != nil {
		t.Fatal(err)
	}
	if err := d.UpdateUserOrgStatus(ctx(), uid, org, StatusDisabled); err != nil {
		t.Fatal(err)
	}
	if ok, _ := d.UserHasFeature(ctx(), uid, org, FeatureTaskEmail); ok {
		t.Fatal("disabled member should not have task_email")
	}
	if features, _ := d.ListUserOrgFeatures(ctx(), uid, org); len(features) != 0 {
		t.Fatalf("disabled member features = %v, want empty", features)
	}
	states, err := d.ListUserOrgFeaturesWithState(ctx(), uid, org)
	if err != nil {
		t.Fatal(err)
	}
	if len(states) != len(AllFeatures) {
		t.Fatalf("states = %d, want %d", len(states), len(AllFeatures))
	}
	for _, st := range states {
		if st.Enabled {
			t.Fatalf("disabled member state %s should be false", st.FeatureCode)
		}
	}
}
