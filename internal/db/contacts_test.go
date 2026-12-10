package db

import "testing"

// 邮箱联系人：建禁用账户、幂等复用、目录带禁用标记、启用后转 active
func TestEmailContact(t *testing.T) {
	d := newTestDB(t)
	ctx := ctx()
	orgID, _ := d.EnsureOrg(ctx, "acme")
	alice, err := d.CreateUser(ctx, orgID, "alice", "", "alice@example.com", "h", RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}

	opt, err := d.CreateEmailContact(ctx, orgID, "Partner@External.dev", "Tony~郭")
	if err != nil {
		t.Fatal(err)
	}
	if opt.ID == 0 || !opt.HasEmail || !opt.Disabled {
		t.Fatalf("option = %+v", opt)
	}
	if opt.Name != "partner" { // 邮箱前缀做默认登录名
		t.Fatalf("name = %q", opt.Name)
	}
	if opt.Nickname != "Tony~郭" {
		t.Fatalf("nickname = %q", opt.Nickname)
	}

	// 幂等：同邮箱重复录入返回同一账户
	again, err := d.CreateEmailContact(ctx, orgID, "partner@external.dev ", "")
	if err != nil || again.ID != opt.ID {
		t.Fatalf("idempotent = %+v, %v", again, err)
	}
	if again.Nickname != "Tony~郭" { // 不带昵称的重复录入不覆盖已有昵称
		t.Fatalf("nickname after idempotent = %q", again.Nickname)
	}
	// 带新昵称重复录入：更新显示名
	renamed, err := d.CreateEmailContact(ctx, orgID, "partner@external.dev", "张工")
	if err != nil || renamed.Nickname != "张工" {
		t.Fatalf("rename on re-add = %+v, %v", renamed, err)
	}

	// 目录里能看到（带禁用标记），同组织校验计数也包含禁用账户
	opts, err := d.ListOrgUserOptions(ctx, orgID, alice)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, o := range opts {
		if o.ID == opt.ID {
			found = true
			if !o.Disabled {
				t.Fatal("contact must be disabled in directory")
			}
		}
	}
	if !found {
		t.Fatal("contact missing from directory")
	}
	if n, err := d.CountOrgUsers(ctx, orgID, []int64{opt.ID}); err != nil || n != 1 {
		t.Fatalf("CountOrgUsers = %d, %v", n, err)
	}

	// 不带昵称：占位昵称取 @ 前内容（partner），不是完整邮箱
	solo, err := d.CreateEmailContact(ctx, orgID, "solo@external.dev", "")
	if err != nil {
		t.Fatal(err)
	}
	if solo.Nickname != "solo" {
		t.Fatalf("default nickname = %q (want 邮箱前缀)", solo.Nickname)
	}

	// 启用：关系翻 active，目录标记消失
	if err := d.ActivateUserOrg(ctx, opt.ID, orgID); err != nil {
		t.Fatal(err)
	}
	opts, _ = d.ListOrgUserOptions(ctx, orgID, alice)
	for _, o := range opts {
		if o.ID == opt.ID && o.Disabled {
			t.Fatal("contact still disabled after activate")
		}
	}
}
