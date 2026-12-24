package db

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func e2eTestArgs(t *testing.T, size int64) E2EOpenOptions {
	t.Helper()
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	if err := os.Mkdir(dataDir, 0o700); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(dataDir, "test.db")
	f, err := os.OpenFile(dbPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if size > 0 {
		if _, err := f.Write(make([]byte, size)); err != nil {
			f.Close()
			t.Fatal(err)
		}
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	dbInfo, err := os.Stat(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	dirInfo, err := os.Stat(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	dst := dbInfo.Sys().(*syscall.Stat_t)
	dirSt := dirInfo.Sys().(*syscall.Stat_t)
	return E2EOpenOptions{
		DBPath:         dbPath,
		ExpectedDBDev:  int64(dst.Dev),
		ExpectedDBIno:  int64(dst.Ino),
		ExpectedDirDev: int64(dirSt.Dev),
		ExpectedDirIno: int64(dirSt.Ino),
	}
}

func TestOpenE2EFreshBootstrap(t *testing.T) {
	if got, err := E2ESchemaSHA256(); err != nil {
		t.Fatalf("schema digest: %v", err)
	} else if got != E2EExpectedSchemaSHA256 {
		t.Fatalf("schema digest = %s, want %s", got, E2EExpectedSchemaSHA256)
	}

	opts := e2eTestArgs(t, 0)
	d, info, err := OpenE2EFresh(opts)
	if err != nil {
		t.Fatalf("OpenE2EFresh: %v", err)
	}
	defer d.Close()

	if info.State != E2EInitStateOpen || !info.FreshBootstrap || info.SchemaVersion != E2EMigrationsFinalVersion ||
		info.SchemaSHA256 != E2EExpectedSchemaSHA256 || info.DBDev != opts.ExpectedDBDev || info.DBIno != opts.ExpectedDBIno {
		t.Fatalf("unexpected init info: %+v", info)
	}

	var roles int
	if err := d.conn.QueryRow(`SELECT COUNT(*) FROM roles`).Scan(&roles); err != nil {
		t.Fatalf("count roles: %v", err)
	}
	if roles != 3 {
		t.Fatalf("roles = %d, want 3", roles)
	}
	var version int
	var dirty bool
	if err := d.conn.QueryRow(`SELECT version, dirty FROM schema_migrations`).Scan(&version, &dirty); err != nil {
		t.Fatalf("read schema_migrations: %v", err)
	}
	if version != E2EMigrationsFinalVersion || dirty {
		t.Fatalf("schema_migrations = %d/%v", version, dirty)
	}
	var schemaSum string
	if err := d.conn.QueryRow(`SELECT sha256 FROM schema_sha256 WHERE version=?`, E2EMigrationsFinalVersion).Scan(&schemaSum); err != nil {
		t.Fatalf("read schema_sha256: %v", err)
	}
	if schemaSum != E2EExpectedSchemaSHA256 {
		t.Fatalf("schema_sha256 = %s", schemaSum)
	}
	var state string
	var protocol int
	var fresh int
	var dev, ino int64
	var initOrg, initAdmin *int64
	if err := d.conn.QueryRow(`SELECT state, protocol_version, fresh_bootstrap, db_dev, db_ino, initial_org_id, initial_admin_user_id FROM e2e_init_state WHERE id=1`).
		Scan(&state, &protocol, &fresh, &dev, &ino, &initOrg, &initAdmin); err != nil {
		t.Fatalf("read e2e_init_state: %v", err)
	}
	if state != E2EInitStateOpen || protocol != 1 || fresh != 1 || dev != opts.ExpectedDBDev || ino != opts.ExpectedDBIno || initOrg != nil || initAdmin != nil {
		t.Fatalf("e2e_init_state = %s/%d/%d/%d/%d/%v/%v", state, protocol, fresh, dev, ino, initOrg, initAdmin)
	}
}

// TestOpenE2EFreshRejectsInvalid 验证 fresh bootstrap 对身份/文件状态/模式/预存 WAL 的拒绝返回特定错误码：
// wrong dev/ino 与 0644 模式返回 db_identity_mismatch，非空 DB 返回 e2e_existing_db_unsupported，
// 预存 WAL 返回 db_preflight_wrote；防止只判断 err != nil 时错误码契约漂移（DEL-013 F-07）。
func TestOpenE2EFreshRejectsInvalid(t *testing.T) {
	t.Run("wrong dev ino", func(t *testing.T) {
		opts := e2eTestArgs(t, 0)
		opts.ExpectedDBIno++
		_, _, err := OpenE2EFresh(opts)
		if err == nil {
			t.Fatal("expected identity mismatch")
		}
		if !strings.Contains(err.Error(), "db_identity_mismatch") {
			t.Fatalf("err = %v, want db_identity_mismatch", err)
		}
	})
	t.Run("non-empty db", func(t *testing.T) {
		opts := e2eTestArgs(t, 16)
		_, _, err := OpenE2EFresh(opts)
		if err == nil {
			t.Fatal("expected existing db rejection")
		}
		if !strings.Contains(err.Error(), "e2e_existing_db_unsupported") {
			t.Fatalf("err = %v, want e2e_existing_db_unsupported", err)
		}
	})
	t.Run("preexisting wal", func(t *testing.T) {
		opts := e2eTestArgs(t, 0)
		if err := os.WriteFile(opts.DBPath+"-wal", nil, 0o600); err != nil {
			t.Fatal(err)
		}
		_, _, err := OpenE2EFresh(opts)
		if err == nil {
			t.Fatal("expected preexisting wal rejection")
		}
		if !strings.Contains(err.Error(), "db_preflight_wrote") {
			t.Fatalf("err = %v, want db_preflight_wrote", err)
		}
	})
	t.Run("bad mode", func(t *testing.T) {
		opts := e2eTestArgs(t, 0)
		if err := os.Chmod(opts.DBPath, 0o644); err != nil {
			t.Fatal(err)
		}
		_, _, err := OpenE2EFresh(opts)
		if err == nil {
			t.Fatal("expected mode rejection")
		}
		if !strings.Contains(err.Error(), "db_identity_mismatch") {
			t.Fatalf("err = %v, want db_identity_mismatch", err)
		}
	})
}

// TestE2EValidateOpenDataWhitelist 验证 OPEN 数据校验复用统一元数据白名单：
// fresh OPEN 校验通过，插入业务表 orgs 行后返回 init_state_inconsistent；
// 防止白名单去重改动（DEL-013 F-05）造成豁免范围漂移。
func TestE2EValidateOpenDataWhitelist(t *testing.T) {
	ctx := context.Background()
	opts := e2eTestArgs(t, 0)
	d, _, err := OpenE2EFresh(opts)
	if err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	defer d.Close()
	conn, err := d.conn.Conn(ctx)
	if err != nil {
		t.Fatalf("pinned conn: %v", err)
	}
	defer conn.Close()
	if err := e2eValidateOpenData(conn, ctx); err != nil {
		t.Fatalf("fresh OPEN data validation: %v", err)
	}
	if _, err := conn.ExecContext(ctx, `INSERT INTO orgs(id, name) VALUES(1, 'Acme')`); err != nil {
		t.Fatalf("insert business row: %v", err)
	}
	err = e2eValidateOpenData(conn, ctx)
	if err == nil || !strings.Contains(err.Error(), "init_state_inconsistent") {
		t.Fatalf("validate after business row err = %v, want init_state_inconsistent", err)
	}
}

func TestOpenE2EVerifiedReopenOpen(t *testing.T) {
	opts := e2eTestArgs(t, 0)
	d, _, err := OpenE2EFresh(opts)
	if err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	if err := d.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	d2, info, err := OpenE2EVerified(opts)
	if err != nil {
		t.Fatalf("reopen OPEN: %v", err)
	}
	defer d2.Close()
	if info.State != E2EInitStateOpen || !info.FreshBootstrap || info.SchemaSHA256 != E2EExpectedSchemaSHA256 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

func TestOpenE2EVerifiedClosed(t *testing.T) {
	opts := e2eTestArgs(t, 0)
	d, _, err := OpenE2EFresh(opts)
	if err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	if _, err := d.conn.Exec(`INSERT INTO orgs(id, name) VALUES(1, 'Acme')`); err != nil {
		t.Fatal(err)
	}
	if _, err := d.conn.Exec(`INSERT INTO users(id, name, password_hash, is_platform_admin, email) VALUES(1, 'Admin', 'hash', 1, 'admin@example.com')`); err != nil {
		t.Fatal(err)
	}
	if _, err := d.conn.Exec(`INSERT INTO user_orgs(user_id, org_id, role, status) VALUES(1, 1, 'owner', 'active')`); err != nil {
		t.Fatal(err)
	}
	if _, err := d.conn.Exec(`UPDATE e2e_init_state SET state=?, initial_org_id=1, initial_admin_user_id=1 WHERE id=1`, E2EInitStateClosed); err != nil {
		t.Fatal(err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	d2, info, err := OpenE2EVerified(opts)
	if err != nil {
		t.Fatalf("reopen CLOSED: %v", err)
	}
	defer d2.Close()
	if info.State != E2EInitStateClosed {
		t.Fatalf("state = %s, want CLOSED", info.State)
	}
}

func TestOpenE2EVerifiedInitializingPersistsBroken(t *testing.T) {
	opts := e2eTestArgs(t, 0)
	d, _, err := OpenE2EFresh(opts)
	if err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	if _, err := d.conn.Exec(`UPDATE e2e_init_state SET state=? WHERE id=1`, E2EInitStateInitializing); err != nil {
		t.Fatal(err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	if _, _, err := OpenE2EVerified(opts); err == nil {
		t.Fatal("expected INITIALIZING to fail closed")
	}
	// 重新打开验证已持久化 BROKEN 且 initial IDs 为空
	d2, info, err := OpenE2EVerified(opts)
	if err == nil {
		d2.Close()
		t.Fatal("expected BROKEN to fail closed")
	}
	if info.State != "" {
		t.Fatalf("BROKEN must not return info: %+v", info)
	}
	var state string
	if err := d2ReadState(t, opts, &state); err != nil {
		t.Fatalf("read state: %v", err)
	}
	if state != E2EInitStateBroken {
		t.Fatalf("persisted state = %q, want BROKEN", state)
	}
}

func TestOpenE2EVerifiedBrokenRefused(t *testing.T) {
	opts := e2eTestArgs(t, 0)
	d, _, err := OpenE2EFresh(opts)
	if err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	if _, err := d.conn.Exec(`UPDATE e2e_init_state SET state=? WHERE id=1`, E2EInitStateBroken); err != nil {
		t.Fatal(err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	if _, _, err := OpenE2EVerified(opts); err == nil {
		t.Fatal("expected BROKEN to fail closed")
	}
	var state string
	if err := d2ReadState(t, opts, &state); err != nil {
		t.Fatalf("read state: %v", err)
	}
	if state != E2EInitStateBroken {
		t.Fatalf("state changed to %q", state)
	}
}

func d2ReadState(t *testing.T, opts E2EOpenOptions, state *string) error {
	t.Helper()
	raw, err := sql.Open("sqlite3", "file:"+opts.DBPath+"?mode=ro&_query_only=1")
	if err != nil {
		return err
	}
	defer raw.Close()
	return raw.QueryRow(`SELECT state FROM e2e_init_state WHERE id=1`).Scan(state)
}

func TestE2EFreshWALSHMLockIdentity(t *testing.T) {
	opts := e2eTestArgs(t, 0)
	d, info, err := OpenE2EFresh(opts)
	if err != nil {
		t.Fatalf("OpenE2EFresh: %v", err)
	}
	if info.WALDev <= 0 || info.WALIno <= 0 || info.SHMDev <= 0 || info.SHMIno <= 0 {
		t.Fatalf("missing WAL/SHM identity in info: %+v", info)
	}
	lockPath := filepath.Join(filepath.Dir(opts.DBPath), "e2e-open.lock")
	lockInfo, err := os.Lstat(lockPath)
	if err != nil {
		t.Fatalf("sidecar lock missing: %v", err)
	}
	if !lockInfo.Mode().IsRegular() || lockInfo.Mode().Perm() != 0o600 {
		t.Fatalf("sidecar lock mode = %v", lockInfo.Mode())
	}
	lockSt := lockInfo.Sys().(*syscall.Stat_t)
	if int64(lockSt.Ino) == opts.ExpectedDBIno {
		t.Fatal("sidecar lock inode must differ from db inode")
	}
	for _, suffix := range []string{"-wal", "-shm"} {
		stInfo, err := os.Lstat(opts.DBPath + suffix)
		if err != nil {
			t.Fatalf("%s stat: %v", suffix, err)
		}
		if stInfo.Mode().Perm() != 0o600 {
			t.Fatalf("%s mode = %04o, want 0600", suffix, stInfo.Mode().Perm())
		}
	}

	// 同一 DB 再次 open 应因边车锁失败
	if _, _, err := OpenE2EVerified(opts); err == nil {
		t.Fatal("second open while locked should fail")
	}
	if err := d.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	d2, _, err := OpenE2EVerified(opts)
	if err != nil {
		t.Fatalf("reopen after unlock: %v", err)
	}
	_ = d2.Close()
}

func TestOpenE2EVerifiedRejectsMalformedWALSHM(t *testing.T) {
	opts := e2eTestArgs(t, 0)
	d, _, err := OpenE2EFresh(opts)
	if err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(opts.DBPath+"-wal", nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := OpenE2EVerified(opts); err == nil {
		t.Fatal("malformed WAL mode should fail closed")
	}
}

func TestOpenE2EVerifiedLegacyDBFailsClosedWithoutMigration(t *testing.T) {
	opts := e2eTestArgs(t, 0)
	legacy, err := Open(opts.DBPath)
	if err != nil {
		t.Fatalf("open legacy: %v", err)
	}
	if err := legacy.Close(); err != nil {
		t.Fatal(err)
	}
	if _, _, err := OpenE2EVerified(opts); err == nil {
		t.Fatal("legacy db without e2e state must fail closed")
	}
	legacy2, err := Open(opts.DBPath)
	if err != nil {
		t.Fatalf("legacy reopen after guard rejection: %v", err)
	}
	defer legacy2.Close()
	if ok, err := hasTable(legacy2.conn, "e2e_init_state"); err != nil || ok {
		t.Fatalf("guard must not create e2e_init_state on legacy db: ok=%v err=%v", ok, err)
	}
	if ok, err := hasTable(legacy2.conn, "schema_sha256"); err != nil || ok {
		t.Fatalf("guard must not create schema_sha256 on legacy db: ok=%v err=%v", ok, err)
	}
}
