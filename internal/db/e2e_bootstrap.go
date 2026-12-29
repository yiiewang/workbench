package db

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/yiiewang/workbench/internal/sqlitevec"
)

// E2E guard 初始化状态机常量与 schema 契约（见 STAGE10_1A_2_E2E_HARNESS_DESIGN §5.1.2）。
const (
	E2EInitStateOpen         = "OPEN"
	E2EInitStateInitializing = "INITIALIZING"
	E2EInitStateClosed       = "CLOSED"
	E2EInitStateBroken       = "BROKEN"

	E2EInitGuardProtocolVersion = 1
	E2EMigrationsFinalVersion   = 38
	E2EExpectedSchemaSHA256     = "73d27c4f34cb9d81f535e060016bb0ba43048f2ecf1ecaa324d2403e90437d4b"
)

var e2eExpectedMigrationNames = []string{
	"000001_core.up.sql",
	"000002_tasks.up.sql",
	"000003_files_rag.up.sql",
	"000004_ai_sessions.up.sql",
	"000005_pipeline_runs.up.sql",
	"000006_jobs.up.sql",
	"000007_session_summary.up.sql",
	"000008_task_tags.up.sql",
	"000009_task_reminders.up.sql",
	"000010_inbox_audit.up.sql",
	"000011_task_repeat.up.sql",
	"000012_audit_scope.up.sql",
	"000013_audit_target_label.up.sql",
	"000014_task_parent.up.sql",
	"000015_research.up.sql",
	"000016_state.up.sql",
	"000017_drop_research.up.sql",
	"000018_global_daily_summary_email.up.sql",
	"000019_task_completed_at.up.sql",
	"000020_restore_session_messages.up.sql",
	"000021_memories.up.sql",
	"000022_drop_job_state_content.up.sql",
	"000023_users_email_key.up.sql",
	"000024_task_cc.up.sql",
	"000025_users_nickname.up.sql",
	"000026_contact_nickname_prefix.up.sql",
	"000027_mail_logs.up.sql",
	"000028_inbox_archive.up.sql",
	"000029_inbox_outcome.up.sql",
	"000030_ai_runs_session.up.sql",
	"000031_user_org_feature_task_email.up.sql",
	"000032_execution_events.up.sql",
	"000033_workspace_artifacts.up.sql",
	"000034_workflow_versioning.up.sql",
	"000035_domain_events.up.sql",
	"000036_workspace_profiles.up.sql",
	"000037_plugins.up.sql",
	"000038_business_objects.up.sql",
}

// E2EOpenOptions fresh DB 身份与路径预期（来自临时 config 的 server.e2e）。
type E2EOpenOptions struct {
	DBPath         string
	ExpectedDBDev  int64
	ExpectedDBIno  int64
	ExpectedDirDev int64
	ExpectedDirIno int64
}

// E2EInitInfo 服务端实际校验并持久化后的初始化状态快照。
type E2EInitInfo struct {
	State          string
	FreshBootstrap bool
	DBDev          int64
	DBIno          int64
	WALDev         int64
	WALIno         int64
	SHMDev         int64
	SHMIno         int64
	SchemaVersion  int
	SchemaSHA256   string
}

var e2eUmaskOnce sync.Once

// e2eEnsureUmask 在 guard 路径打开 SQLite 前将进程 umask 收紧到 0077，
// 确保 SQLite 创建的 WAL/SHM 权限为 0600。
func e2eEnsureUmask() {
	e2eUmaskOnce.Do(func() { syscall.Umask(0o077) })
}

func e2eAcquireSidecarLock(opts E2EOpenOptions) (*os.File, error) {
	lockPath := filepath.Join(filepath.Dir(opts.DBPath), "e2e-open.lock")
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0o600)
	if err != nil {
		return nil, fmt.Errorf("db_lock_failed: open sidecar lock: %w", err)
	}
	info, err := os.Lstat(lockPath)
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("db_lock_failed: stat sidecar lock: %w", err)
	}
	if !info.Mode().IsRegular() || info.Mode().Perm() != 0o600 {
		f.Close()
		return nil, fmt.Errorf("db_lock_failed: sidecar lock must be regular 0600")
	}
	if st, ok := info.Sys().(*syscall.Stat_t); !ok || st.Nlink != 1 || int64(st.Uid) != int64(os.Getuid()) ||
		(int64(st.Dev) == opts.ExpectedDBDev && int64(st.Ino) == opts.ExpectedDBIno) {
		f.Close()
		return nil, fmt.Errorf("db_lock_failed: sidecar lock identity invalid")
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, fmt.Errorf("db_locked: sidecar lock held: %w", err)
	}
	return f, nil
}

func e2eStatWALSHM(path string) (dev, ino int64, err error) {
	info, err := os.Lstat(path)
	if err != nil {
		return 0, 0, err
	}
	if !info.Mode().IsRegular() || info.Mode().Perm() != 0o600 {
		return 0, 0, fmt.Errorf("%s must be regular 0600", filepath.Base(path))
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st.Nlink != 1 || int64(st.Uid) != int64(os.Getuid()) {
		return 0, 0, fmt.Errorf("%s nlink/uid invalid", filepath.Base(path))
	}
	return int64(st.Dev), int64(st.Ino), nil
}

func e2eUpMigrations() ([]string, error) {
	entries, err := fs.ReadDir(migrationsFS, "migrations")
	if err != nil {
		return nil, fmt.Errorf("schema_digest_read_failed: %w", err)
	}
	if len(entries) != len(e2eExpectedMigrationNames)*2 {
		return nil, fmt.Errorf("schema_digest_order_mismatch: got %d entries", len(entries))
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".up.sql") {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)
	if len(names) != len(e2eExpectedMigrationNames) {
		return nil, fmt.Errorf("schema_digest_order_mismatch: got %d up files", len(names))
	}
	for i, want := range e2eExpectedMigrationNames {
		if names[i] != want {
			return nil, fmt.Errorf("schema_digest_order_mismatch: index %d got %s want %s", i, names[i], want)
		}
	}
	return names, nil
}

// E2ESchemaSHA256 从 embed.FS 按固定顺序原样拼接 38 个 up 迁移计算摘要。
func E2ESchemaSHA256() (string, error) {
	names, err := e2eUpMigrations()
	if err != nil {
		return "", err
	}
	h := sha256.New()
	for _, name := range names {
		data, rerr := migrationsFS.ReadFile("migrations/" + name)
		if rerr != nil {
			return "", fmt.Errorf("schema_digest_read_failed: %s: %w", name, rerr)
		}
		h.Write(data)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func e2eCheckFileIdentity(path string, opts E2EOpenOptions, requireEmpty bool) error {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return fmt.Errorf("db_identity_mismatch: db path must be clean absolute: %q", path)
	}
	info, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf("db_identity_mismatch: stat db: %w", err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("db_identity_mismatch: db must be regular file")
	}
	if info.Mode().Perm() != 0o600 {
		return fmt.Errorf("db_identity_mismatch: db mode must be 0600, got %04o", info.Mode().Perm())
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return fmt.Errorf("db_identity_mismatch: unsupported stat type")
	}
	if st.Nlink != 1 {
		return fmt.Errorf("db_identity_mismatch: db nlink must be 1, got %d", st.Nlink)
	}
	if int64(st.Dev) != opts.ExpectedDBDev || int64(st.Ino) != opts.ExpectedDBIno {
		return fmt.Errorf("db_identity_mismatch: db dev/ino %d/%d want %d/%d",
			st.Dev, st.Ino, opts.ExpectedDBDev, opts.ExpectedDBIno)
	}
	if requireEmpty && info.Size() != 0 {
		return fmt.Errorf("e2e_existing_db_unsupported: fresh bootstrap requires empty zero-size db, got %d bytes", info.Size())
	}
	dir := filepath.Dir(path)
	dirInfo, err := os.Lstat(dir)
	if err != nil {
		return fmt.Errorf("db_identity_mismatch: stat db dir: %w", err)
	}
	if !dirInfo.IsDir() {
		return fmt.Errorf("db_identity_mismatch: db parent must be directory")
	}
	dst, ok := dirInfo.Sys().(*syscall.Stat_t)
	if !ok || int64(dst.Dev) != opts.ExpectedDirDev || int64(dst.Ino) != opts.ExpectedDirIno {
		return fmt.Errorf("db_identity_mismatch: db dir dev/ino mismatch")
	}
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		if _, serr := os.Lstat(path + suffix); !os.IsNotExist(serr) {
			return fmt.Errorf("db_preflight_wrote: unexpected %s before open", suffix)
		}
	}
	return nil
}

func e2eCountOpenFDsFor(dev, ino int64) (int, error) {
	entries, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		return 0, fmt.Errorf("db_identity_unverifiable: read /proc/self/fd: %w", err)
	}
	count := 0
	for _, e := range entries {
		target, rerr := os.Readlink(filepath.Join("/proc/self/fd", e.Name()))
		if rerr != nil {
			continue
		}
		st, serr := os.Stat(target)
		if serr != nil {
			continue
		}
		sys, ok := st.Sys().(*syscall.Stat_t)
		if ok && int64(sys.Dev) == dev && int64(sys.Ino) == ino {
			count++
		}
	}
	return count, nil
}

// OpenE2EFresh 对 Harness 独占创建的全新空 DB 做身份校验，并在单事务内执行
// 31 个 embed up 迁移 + schema_migrations/schema_sha256/e2e_init_state(OPEN) 持久化。
// 既有 DB、身份不符、WAL/SHM 预存等一律 fail closed（不迁移、不写入）。
func OpenE2EFresh(opts E2EOpenOptions) (*DB, E2EInitInfo, error) {
	if err := e2eCheckFileIdentity(opts.DBPath, opts, true); err != nil {
		return nil, E2EInitInfo{}, err
	}
	schemaSum, err := E2ESchemaSHA256()
	if err != nil {
		return nil, E2EInitInfo{}, err
	}
	if schemaSum != E2EExpectedSchemaSHA256 {
		return nil, E2EInitInfo{}, fmt.Errorf("schema_sha256_mismatch: got %s", schemaSum)
	}
	if err := sqlitevec.AutoChecked(); err != nil {
		return nil, E2EInitInfo{}, fmt.Errorf("sqlite_open_unsupported: %w", err)
	}
	e2eEnsureUmask()
	lockFile, err := e2eAcquireSidecarLock(opts)
	if err != nil {
		return nil, E2EInitInfo{}, err
	}
	lockOwned := true
	defer func() {
		if lockOwned && lockFile != nil {
			_ = syscall.Flock(int(lockFile.Fd()), syscall.LOCK_UN)
			_ = lockFile.Close()
		}
	}()

	ctx := context.Background()
	dsn := "file:" + opts.DBPath + "?mode=rw&_query_only=1&_txlock=immediate&_busy_timeout=5000"
	sqlDB, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, E2EInitInfo{}, fmt.Errorf("open database: %w", err)
	}
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)
	sqlDB.SetConnMaxLifetime(0)
	sqlDB.SetConnMaxIdleTime(0)

	conn, err := sqlDB.Conn(ctx)
	if err != nil {
		sqlDB.Close()
		return nil, E2EInitInfo{}, fmt.Errorf("open pinned conn: %w", err)
	}
	cleanup := func() {
		_ = conn.Close()
		_ = sqlDB.Close()
	}

	var seq int
	var dbFileName string
	if err := conn.QueryRowContext(ctx, `PRAGMA database_list`).Scan(&seq, new(string), &dbFileName); err != nil {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_identity_mismatch: pragma database_list: %w", err)
	}
	if n, ferr := e2eCountOpenFDsFor(opts.ExpectedDBDev, opts.ExpectedDBIno); ferr != nil {
		cleanup()
		return nil, E2EInitInfo{}, ferr
	} else if n != 1 {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_identity_mismatch: expected exactly 1 db fd, got %d", n)
	}
	openedInfo, oerr := os.Stat(dbFileName)
	if oerr != nil {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_identity_mismatch: stat opened path: %w", oerr)
	}
	if ost, ok := openedInfo.Sys().(*syscall.Stat_t); !ok || int64(ost.Dev) != opts.ExpectedDBDev || int64(ost.Ino) != opts.ExpectedDBIno {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_identity_mismatch: opened path %q identity mismatch", dbFileName)
	}

	var tableCount int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'`).Scan(&tableCount); err != nil {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_preflight_failed: %w", err)
	}
	if tableCount != 0 {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_preflight_failed: fresh db must have no user tables, got %d", tableCount)
	}
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		if _, serr := os.Lstat(opts.DBPath + suffix); !os.IsNotExist(serr) {
			cleanup()
			return nil, E2EInitInfo{}, fmt.Errorf("db_preflight_wrote: %s appeared during read-only preflight", suffix)
		}
	}

	if _, err := conn.ExecContext(ctx, `PRAGMA query_only=0`); err != nil {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_bootstrap_failed: query_only off: %w", err)
	}
	var qo int
	if err := conn.QueryRowContext(ctx, `PRAGMA query_only`).Scan(&qo); err != nil || qo != 0 {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_bootstrap_failed: query_only readback=%d err=%v", qo, err)
	}
	if _, err := conn.ExecContext(ctx, `PRAGMA foreign_keys=OFF`); err != nil {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_bootstrap_failed: foreign_keys off: %w", err)
	}
	var fk int
	if err := conn.QueryRowContext(ctx, `PRAGMA foreign_keys`).Scan(&fk); err != nil || fk != 0 {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_bootstrap_failed: foreign_keys readback=%d err=%v", fk, err)
	}
	var mode string
	if err := conn.QueryRowContext(ctx, `PRAGMA journal_mode=WAL`).Scan(&mode); err != nil || strings.ToLower(mode) != "wal" {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_bootstrap_failed: journal_mode readback=%q err=%v", mode, err)
	}

	names, err := e2eUpMigrations()
	if err != nil {
		cleanup()
		return nil, E2EInitInfo{}, err
	}
	tx, err := conn.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_bootstrap_failed: begin tx: %w", err)
	}
	rolledBack := false
	rollback := func() {
		if !rolledBack {
			_ = tx.Rollback()
			rolledBack = true
		}
	}
	for _, name := range names {
		raw, rerr := migrationsFS.ReadFile("migrations/" + name)
		if rerr != nil {
			rollback()
			cleanup()
			return nil, E2EInitInfo{}, fmt.Errorf("db_bootstrap_failed: read %s: %w", name, rerr)
		}
		if _, eerr := tx.ExecContext(ctx, string(raw)); eerr != nil {
			rollback()
			cleanup()
			return nil, E2EInitInfo{}, fmt.Errorf("db_bootstrap_failed: apply %s: %w", name, eerr)
		}
	}
	meta := []string{
		`CREATE TABLE schema_migrations (version uint64,dirty bool)`,
		`CREATE UNIQUE INDEX version_unique ON schema_migrations (version)`,
		`CREATE TABLE schema_sha256 (version INTEGER, sha256 TEXT)`,
		`CREATE TABLE e2e_init_state (
			id INTEGER PRIMARY KEY CHECK(id=1),
			state TEXT NOT NULL CHECK(state IN ('OPEN','INITIALIZING','CLOSED','BROKEN')),
			protocol_version INTEGER NOT NULL CHECK(protocol_version=1),
			fresh_bootstrap INTEGER NOT NULL CHECK(fresh_bootstrap=1),
			db_dev INTEGER NOT NULL,
			db_ino INTEGER NOT NULL,
			initial_org_id INTEGER,
			initial_admin_user_id INTEGER,
			updated_at TEXT NOT NULL,
			CHECK(state IN ('OPEN','INITIALIZING','BROKEN') OR (initial_org_id IS NOT NULL AND initial_org_id>0 AND initial_admin_user_id IS NOT NULL AND initial_admin_user_id>0)),
			CHECK(state IN ('CLOSED','BROKEN') OR (initial_org_id IS NULL AND initial_admin_user_id IS NULL))
		)`,
	}
	for _, stmt := range meta {
		if _, eerr := tx.ExecContext(ctx, stmt); eerr != nil {
			rollback()
			cleanup()
			return nil, E2EInitInfo{}, fmt.Errorf("db_bootstrap_failed: meta ddl: %w", eerr)
		}
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, eerr := tx.ExecContext(ctx, `INSERT INTO schema_migrations(version, dirty) VALUES(?, ?)`, E2EMigrationsFinalVersion, false); eerr != nil {
		rollback()
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_bootstrap_failed: schema_migrations: %w", eerr)
	}
	if _, eerr := tx.ExecContext(ctx, `INSERT INTO schema_sha256(version, sha256) VALUES(?, ?)`, E2EMigrationsFinalVersion, schemaSum); eerr != nil {
		rollback()
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_bootstrap_failed: schema_sha256: %w", eerr)
	}
	if _, eerr := tx.ExecContext(ctx,
		`INSERT INTO e2e_init_state(id, state, protocol_version, fresh_bootstrap, db_dev, db_ino, initial_org_id, initial_admin_user_id, updated_at)
		 VALUES(1, ?, ?, 1, ?, ?, NULL, NULL, ?)`,
		E2EInitStateOpen, E2EInitGuardProtocolVersion, opts.ExpectedDBDev, opts.ExpectedDBIno, now); eerr != nil {
		rollback()
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_bootstrap_failed: init state: %w", eerr)
	}
	if err := tx.Commit(); err != nil {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_bootstrap_failed: commit: %w", err)
	}
	rolledBack = true

	if _, err := conn.ExecContext(ctx, `PRAGMA foreign_keys=ON`); err != nil {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_bootstrap_failed: foreign_keys on: %w", err)
	}
	if err := conn.QueryRowContext(ctx, `PRAGMA foreign_keys`).Scan(&fk); err != nil || fk != 1 {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_bootstrap_failed: foreign_keys readback=%d err=%v", fk, err)
	}
	rows, err := conn.QueryContext(ctx, `PRAGMA foreign_key_check`)
	if err != nil {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_bootstrap_failed: foreign_key_check: %w", err)
	}
	fkBad := rows.Next()
	rows.Close()
	if fkBad {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_bootstrap_failed: foreign_key_check returned rows")
	}

	var persistedState string
	var storedDev, storedIno int64
	if err := conn.QueryRowContext(ctx,
		`SELECT state, db_dev, db_ino FROM e2e_init_state WHERE id=1`).Scan(&persistedState, &storedDev, &storedIno); err != nil {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_bootstrap_failed: read state: %w", err)
	}
	if persistedState != E2EInitStateOpen || storedDev != opts.ExpectedDBDev || storedIno != opts.ExpectedDBIno {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_bootstrap_failed: unexpected persisted state %q %d/%d", persistedState, storedDev, storedIno)
	}

	// 授权写后校验 WAL/SHM 精确身份与每个文件的唯一 fd。
	walDev, walIno, werr := e2eStatWALSHM(opts.DBPath + "-wal")
	if werr != nil {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_wal_identity_mismatch: %w", werr)
	}
	shmDev, shmIno, serr := e2eStatWALSHM(opts.DBPath + "-shm")
	if serr != nil {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_wal_identity_mismatch: %w", serr)
	}
	for name, id := range map[string][2]int64{
		"main": {storedDev, storedIno},
		"wal":  {walDev, walIno},
		"shm":  {shmDev, shmIno},
	} {
		n, ferr := e2eCountOpenFDsFor(id[0], id[1])
		if ferr != nil {
			cleanup()
			return nil, E2EInitInfo{}, ferr
		}
		if n != 1 {
			cleanup()
			return nil, E2EInitInfo{}, fmt.Errorf("db_wal_identity_mismatch: expected exactly 1 %s fd, got %d", name, n)
		}
	}

	if err := conn.Close(); err != nil {
		sqlDB.Close()
		return nil, E2EInitInfo{}, fmt.Errorf("release pinned conn: %w", err)
	}
	lockOwned = false
	return &DB{conn: sqlDB, path: opts.DBPath, lockFile: lockFile}, E2EInitInfo{
		State:          persistedState,
		FreshBootstrap: true,
		DBDev:          storedDev,
		DBIno:          storedIno,
		WALDev:         walDev,
		WALIno:         walIno,
		SHMDev:         shmDev,
		SHMIno:         shmIno,
		SchemaVersion:  E2EMigrationsFinalVersion,
		SchemaSHA256:   schemaSum,
	}, nil
}

// OpenE2EVerified 是 guard 启动路径统一入口：空库走 fresh bootstrap，
// 既有库走只读分类与状态校验（OPEN/CLOSED 可服务；INITIALIZING 持久化 BROKEN 后 fail closed；
// BROKEN/缺失/损坏/不一致一律 fail closed，不迁移、不写业务）。
func OpenE2EVerified(opts E2EOpenOptions) (*DB, E2EInitInfo, error) {
	if err := e2eCheckFileIdentity(opts.DBPath, opts, false); err != nil {
		return nil, E2EInitInfo{}, err
	}
	info, err := os.Lstat(opts.DBPath)
	if err != nil {
		return nil, E2EInitInfo{}, fmt.Errorf("db_identity_mismatch: stat db: %w", err)
	}
	if info.Size() == 0 {
		return OpenE2EFresh(opts)
	}
	return openE2EExisting(opts)
}

func e2eTableExists(conn *sql.Conn, ctx context.Context, name string) (bool, error) {
	var n int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?`, name).Scan(&n); err != nil {
		return false, err
	}
	return n > 0, nil
}

func e2eRolesExact(conn *sql.Conn, ctx context.Context) error {
	rows, err := conn.QueryContext(ctx, `SELECT id, name FROM roles ORDER BY id`)
	if err != nil {
		return err
	}
	defer rows.Close()
	type role struct {
		id   int
		name string
	}
	var got []role
	for rows.Next() {
		var r role
		if err := rows.Scan(&r.id, &r.name); err != nil {
			return err
		}
		got = append(got, r)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	want := []role{{1, "admin"}, {2, "user"}, {3, "org_admin"}}
	if len(got) != len(want) {
		return fmt.Errorf("roles seed mismatch: got %d rows", len(got))
	}
	for i := range want {
		if got[i] != want[i] {
			return fmt.Errorf("roles seed mismatch at %d: got %+v want %+v", i, got[i], want[i])
		}
	}
	return nil
}

func e2eValidateOpenData(conn *sql.Conn, ctx context.Context) error {
	rows, err := conn.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'`)
	if err != nil {
		return err
	}
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return err
		}
		tables = append(tables, name)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	for _, name := range tables {
		if e2eIsMetaTable(name) {
			continue
		}
		var n int
		if err := conn.QueryRowContext(ctx, fmt.Sprintf(`SELECT COUNT(*) FROM "%s"`, strings.ReplaceAll(name, `"`, `""`))).Scan(&n); err != nil {
			return fmt.Errorf("open data check %s: %w", name, err)
		}
		if n != 0 {
			return fmt.Errorf("init_state_inconsistent: business table %s has %d rows in OPEN state", name, n)
		}
	}
	return e2eRolesExact(conn, ctx)
}

func e2eValidateClosedInit(conn *sql.Conn, ctx context.Context, initialOrgID, initialAdminID int64) error {
	if initialOrgID <= 0 || initialAdminID <= 0 {
		return fmt.Errorf("closed_init_invalid: missing initial org/admin ids")
	}
	var adminFlag int
	var hash, adminName, adminEmail string
	if err := conn.QueryRowContext(ctx, `SELECT is_platform_admin, COALESCE(password_hash,''), COALESCE(name,''), COALESCE(email,'') FROM users WHERE id=?`, initialAdminID).
		Scan(&adminFlag, &hash, &adminName, &adminEmail); err != nil {
		return fmt.Errorf("closed_init_invalid: initial admin: %w", err)
	}
	if adminFlag != 1 || strings.TrimSpace(hash) == "" || strings.TrimSpace(adminName) == "" || strings.TrimSpace(adminEmail) == "" {
		return fmt.Errorf("closed_init_invalid: initial admin invariants failed")
	}
	var orgName string
	if err := conn.QueryRowContext(ctx, `SELECT COALESCE(name,'') FROM orgs WHERE id=?`, initialOrgID).Scan(&orgName); err != nil {
		return fmt.Errorf("closed_init_invalid: initial org: %w", err)
	}
	if strings.TrimSpace(orgName) == "" {
		return fmt.Errorf("closed_init_invalid: initial org name empty")
	}
	var memberCount int
	if err := conn.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM user_orgs WHERE user_id=? AND org_id=? AND status='active' AND role IN ('owner','admin')`,
		initialAdminID, initialOrgID).Scan(&memberCount); err != nil {
		return fmt.Errorf("closed_init_invalid: initial membership: %w", err)
	}
	if memberCount != 1 {
		return fmt.Errorf("closed_init_invalid: initial admin membership missing")
	}
	return nil
}

func e2eCheckForeignKeys(conn *sql.Conn, ctx context.Context) error {
	rows, err := conn.QueryContext(ctx, `PRAGMA foreign_key_check`)
	if err != nil {
		return err
	}
	bad := rows.Next()
	rows.Close()
	if bad {
		return fmt.Errorf("foreign_key_check returned rows")
	}
	return nil
}

func e2eAuthorizeServing(conn *sql.Conn, ctx context.Context) error {
	if _, err := conn.ExecContext(ctx, `PRAGMA query_only=0`); err != nil {
		return fmt.Errorf("query_only off: %w", err)
	}
	var qo int
	if err := conn.QueryRowContext(ctx, `PRAGMA query_only`).Scan(&qo); err != nil || qo != 0 {
		return fmt.Errorf("query_only readback=%d err=%v", qo, err)
	}
	if _, err := conn.ExecContext(ctx, `PRAGMA foreign_keys=ON`); err != nil {
		return fmt.Errorf("foreign_keys on: %w", err)
	}
	var fk int
	if err := conn.QueryRowContext(ctx, `PRAGMA foreign_keys`).Scan(&fk); err != nil || fk != 1 {
		return fmt.Errorf("foreign_keys readback=%d err=%v", fk, err)
	}
	if err := e2eCheckForeignKeys(conn, ctx); err != nil {
		return err
	}
	return nil
}

func e2ePersistBrokenFromInitializing(conn *sql.Conn, ctx context.Context, dev, ino int64) error {
	if _, err := conn.ExecContext(ctx, `PRAGMA query_only=0`); err != nil {
		return fmt.Errorf("query_only off: %w", err)
	}
	var qo int
	if err := conn.QueryRowContext(ctx, `PRAGMA query_only`).Scan(&qo); err != nil || qo != 0 {
		return fmt.Errorf("query_only readback=%d err=%v", qo, err)
	}
	tx, err := conn.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	res, err := tx.ExecContext(ctx,
		`UPDATE e2e_init_state SET state=?, initial_org_id=NULL, initial_admin_user_id=NULL, updated_at=?
		 WHERE id=1 AND state=? AND db_dev=? AND db_ino=?`,
		E2EInitStateBroken, now, E2EInitStateInitializing, dev, ino)
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("update state: %w", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		_ = tx.Rollback()
		return fmt.Errorf("conditional update affected %d rows", n)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

func openE2EExisting(opts E2EOpenOptions) (*DB, E2EInitInfo, error) {
	ctx := context.Background()
	if err := sqlitevec.AutoChecked(); err != nil {
		return nil, E2EInitInfo{}, fmt.Errorf("sqlite_open_unsupported: %w", err)
	}
	e2eEnsureUmask()
	lockFile, err := e2eAcquireSidecarLock(opts)
	if err != nil {
		return nil, E2EInitInfo{}, err
	}
	lockOwned := true
	defer func() {
		if lockOwned && lockFile != nil {
			_ = syscall.Flock(int(lockFile.Fd()), syscall.LOCK_UN)
			_ = lockFile.Close()
		}
	}()
	dsn := "file:" + opts.DBPath + "?mode=rw&_query_only=1&_txlock=immediate&_busy_timeout=5000"
	sqlDB, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, E2EInitInfo{}, fmt.Errorf("open database: %w", err)
	}
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)
	sqlDB.SetConnMaxLifetime(0)
	sqlDB.SetConnMaxIdleTime(0)
	conn, err := sqlDB.Conn(ctx)
	if err != nil {
		sqlDB.Close()
		return nil, E2EInitInfo{}, fmt.Errorf("open pinned conn: %w", err)
	}
	cleanup := func() {
		_ = conn.Close()
		_ = sqlDB.Close()
	}

	var seq int
	var dbFileName string
	if err := conn.QueryRowContext(ctx, `PRAGMA database_list`).Scan(&seq, new(string), &dbFileName); err != nil {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_identity_mismatch: pragma database_list: %w", err)
	}
	if n, ferr := e2eCountOpenFDsFor(opts.ExpectedDBDev, opts.ExpectedDBIno); ferr != nil {
		cleanup()
		return nil, E2EInitInfo{}, ferr
	} else if n != 1 {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_identity_mismatch: expected exactly 1 db fd, got %d", n)
	}
	openedInfo, oerr := os.Stat(dbFileName)
	if oerr != nil {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_identity_mismatch: stat opened path: %w", oerr)
	}
	if ost, ok := openedInfo.Sys().(*syscall.Stat_t); !ok || int64(ost.Dev) != opts.ExpectedDBDev || int64(ost.Ino) != opts.ExpectedDBIno {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_identity_mismatch: opened path %q identity mismatch", dbFileName)
	}

	for _, table := range []string{"schema_migrations", "schema_sha256", "e2e_init_state"} {
		ok, terr := e2eTableExists(conn, ctx, table)
		if terr != nil {
			cleanup()
			return nil, E2EInitInfo{}, fmt.Errorf("init_state_unverifiable: %w", terr)
		}
		if !ok {
			cleanup()
			return nil, E2EInitInfo{}, fmt.Errorf("init_state_missing: table %s not found", table)
		}
	}
	var journalMode string
	if err := conn.QueryRowContext(ctx, `PRAGMA journal_mode`).Scan(&journalMode); err != nil {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("init_state_unverifiable: journal_mode: %w", err)
	}
	if strings.ToLower(journalMode) != "wal" {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("sqlite_open_unsupported: journal_mode=%q want wal", journalMode)
	}

	var migCount int
	var migVersion int
	var migDirty bool
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations`).Scan(&migCount); err != nil || migCount != 1 {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("schema_migration_required_untrusted: schema_migrations rows=%d err=%v", migCount, err)
	}
	if err := conn.QueryRowContext(ctx, `SELECT version, dirty FROM schema_migrations`).Scan(&migVersion, &migDirty); err != nil ||
		migVersion != E2EMigrationsFinalVersion || migDirty {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("schema_migration_required_untrusted: version=%d dirty=%v err=%v", migVersion, migDirty, err)
	}
	expectedSchema, err := E2ESchemaSHA256()
	if err != nil {
		cleanup()
		return nil, E2EInitInfo{}, err
	}
	if expectedSchema != E2EExpectedSchemaSHA256 {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("schema_sha256_mismatch: got %s", expectedSchema)
	}
	var shaCount int
	var storedSchema string
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_sha256`).Scan(&shaCount); err != nil || shaCount != 1 {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("schema_sha256_mismatch: rows=%d err=%v", shaCount, err)
	}
	if err := conn.QueryRowContext(ctx, `SELECT sha256 FROM schema_sha256 WHERE version=?`, E2EMigrationsFinalVersion).Scan(&storedSchema); err != nil ||
		storedSchema != expectedSchema {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("schema_sha256_mismatch: stored=%q want=%q err=%v", storedSchema, expectedSchema, err)
	}

	var stateCount int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM e2e_init_state`).Scan(&stateCount); err != nil || stateCount != 1 {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("init_state_corrupt: rows=%d err=%v", stateCount, err)
	}
	var state string
	var protocol, fresh, dbDev, dbIno int64
	var initialOrg, initialAdmin sql.NullInt64
	if err := conn.QueryRowContext(ctx,
		`SELECT state, protocol_version, fresh_bootstrap, db_dev, db_ino, initial_org_id, initial_admin_user_id FROM e2e_init_state WHERE id=1`).
		Scan(&state, &protocol, &fresh, &dbDev, &dbIno, &initialOrg, &initialAdmin); err != nil {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("init_state_corrupt: %w", err)
	}
	if protocol != E2EInitGuardProtocolVersion || fresh != 1 || dbDev != opts.ExpectedDBDev || dbIno != opts.ExpectedDBIno {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("init_state_untrusted: protocol=%d fresh=%d dev=%d ino=%d", protocol, fresh, dbDev, dbIno)
	}

	info := E2EInitInfo{
		State:          state,
		FreshBootstrap: fresh == 1,
		DBDev:          dbDev,
		DBIno:          dbIno,
		SchemaVersion:  migVersion,
		SchemaSHA256:   storedSchema,
	}
	switch state {
	case E2EInitStateOpen:
		if err := e2eValidateOpenData(conn, ctx); err != nil {
			cleanup()
			return nil, E2EInitInfo{}, err
		}
	case E2EInitStateClosed:
		if err := e2eValidateClosedInit(conn, ctx, initialOrg.Int64, initialAdmin.Int64); err != nil {
			cleanup()
			return nil, E2EInitInfo{}, err
		}
	case E2EInitStateInitializing:
		if perr := e2ePersistBrokenFromInitializing(conn, ctx, opts.ExpectedDBDev, opts.ExpectedDBIno); perr != nil {
			cleanup()
			return nil, E2EInitInfo{}, fmt.Errorf("init_state_broken: persist BROKEN failed: %w", perr)
		}
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("init_state_broken: persisted BROKEN from INITIALIZING; refusing to start")
	case E2EInitStateBroken:
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("init_state_broken: database is in terminal BROKEN state")
	default:
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("init_state_corrupt: unknown state %q", state)
	}

	if err := e2eAuthorizeServing(conn, ctx); err != nil {
		cleanup()
		return nil, E2EInitInfo{}, err
	}
	if info.WALDev, info.WALIno, err = e2eOptionalWALSHMIdentity(opts.DBPath + "-wal"); err != nil {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_wal_identity_mismatch: %w", err)
	}
	if info.SHMDev, info.SHMIno, err = e2eOptionalWALSHMIdentity(opts.DBPath + "-shm"); err != nil {
		cleanup()
		return nil, E2EInitInfo{}, fmt.Errorf("db_wal_identity_mismatch: %w", err)
	}
	if err := conn.Close(); err != nil {
		sqlDB.Close()
		return nil, E2EInitInfo{}, fmt.Errorf("release pinned conn: %w", err)
	}
	lockOwned = false
	return &DB{conn: sqlDB, path: opts.DBPath, lockFile: lockFile}, info, nil
}

func e2eOptionalWALSHMIdentity(path string) (int64, int64, error) {
	if _, err := os.Lstat(path); err != nil {
		if os.IsNotExist(err) {
			return 0, 0, nil
		}
		return 0, 0, err
	}
	dev, ino, err := e2eStatWALSHM(path)
	if err != nil {
		return 0, 0, err
	}
	return dev, ino, nil
}
