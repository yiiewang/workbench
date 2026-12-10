package db

import "testing"

// 三种唯一键都能定位到同一个用户：邮箱 / 手机号 / 用户名
func TestFindUserByIdentity(t *testing.T) {
	d := newTestDB(t)
	ctx := ctx()
	orgID, _ := d.EnsureOrg(ctx, "acme")
	uid, err := d.CreateUser(ctx, orgID, "alice", "13753844526", "alice@example.com", "h", RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}

	cases := []string{
		"alice@example.com",
		"ALICE@Example.com ", // 大小写与空格
		"13753844526",
		"137 5384 4526",  // 常见分隔写法
		"+8613753844526", // 带国际区号
		"alice",          // 用户名
		"ALICE",          // 用户名大小写不敏感
	}
	for _, in := range cases {
		org, _, id, hash, _, exists, ferr := d.FindUserByIdentity(ctx, in)
		if ferr != nil {
			t.Fatalf("%q: %v", in, ferr)
		}
		if !exists || id != uid || hash != "h" || org != orgID {
			t.Fatalf("%q => (%d,%d,%q,exists=%v)", in, org, id, hash, exists)
		}
	}

	// 不存在、空串
	for _, in := range []string{"nobody", "13900000000", "", "  "} {
		if _, _, _, _, _, exists, _ := d.FindUserByIdentity(ctx, in); exists {
			t.Fatalf("%q must not resolve", in)
		}
	}
}

// 纯数字用户名也能登录：手机号查不到时回落到用户名
func TestFindUserByIdentityNumericName(t *testing.T) {
	d := newTestDB(t)
	ctx := ctx()
	orgID, _ := d.EnsureOrg(ctx, "acme")
	uid, err := d.CreateUser(ctx, orgID, "12345678", "", "num@example.com", "h", RoleIDUser)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, id, _, _, exists, _ := d.FindUserByIdentity(ctx, "12345678"); !exists || id != uid {
		t.Fatalf("numeric name login failed: id=%d exists=%v", id, exists)
	}
}
