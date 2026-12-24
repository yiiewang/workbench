package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// 初始化守卫事务错误分类（STAGE10_1A_2_E2E_HARNESS_DESIGN §5.1.2.5）。
var (
	ErrE2EInitStateInvalid = errors.New("e2e init state invalid")
	ErrE2EInitConflict     = errors.New("e2e init conflict")
	ErrE2ECommitUnknown    = errors.New("e2e commit outcome unknown")
)

// DBTX 是 *sql.Conn 与 *sql.Tx 的公共只读/执行接口；所有初始化辅助函数只通过 q 访问数据库。
type DBTX interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func e2eIsMetaTable(name string) bool {
	switch name {
	case "schema_migrations", "schema_sha256", "app_secrets", "e2e_init_state", "roles":
		return true
	}
	return strings.HasPrefix(name, "file_chunk_fts_") || strings.HasPrefix(name, "file_chunk_vec_")
}

// CountBusinessRowsTx 统计除元数据白名单/种子表/shadow 表外各业务表行数。
func CountBusinessRowsTx(ctx context.Context, q DBTX) (map[string]int64, error) {
	rows, err := q.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'`)
	if err != nil {
		return nil, err
	}
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return nil, err
		}
		if !e2eIsMetaTable(name) {
			tables = append(tables, name)
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	out := make(map[string]int64, len(tables))
	for _, name := range tables {
		var n int64
		if err := q.QueryRowContext(ctx, fmt.Sprintf(`SELECT COUNT(*) FROM "%s"`, strings.ReplaceAll(name, `"`, `""`))).Scan(&n); err != nil {
			return nil, fmt.Errorf("count %s: %w", name, err)
		}
		out[name] = n
	}
	return out, nil
}

func InitDataCountsTx(ctx context.Context, q DBTX) (users, orgs, userOrgs, admins int64, err error) {
	if err = q.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&users); err != nil {
		return
	}
	if err = q.QueryRowContext(ctx, `SELECT COUNT(*) FROM orgs`).Scan(&orgs); err != nil {
		return
	}
	if err = q.QueryRowContext(ctx, `SELECT COUNT(*) FROM user_orgs`).Scan(&userOrgs); err != nil {
		return
	}
	err = q.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE is_platform_admin=1`).Scan(&admins)
	return
}

func e2eCheckAllEmptyTx(ctx context.Context, q DBTX) error {
	u, o, uo, admins, err := InitDataCountsTx(ctx, q)
	if err != nil {
		return err
	}
	if u != 0 || o != 0 || uo != 0 || admins != 0 {
		return fmt.Errorf("%w: init data not empty users=%d orgs=%d user_orgs=%d admins=%d",
			ErrE2EInitStateInvalid, u, o, uo, admins)
	}
	counts, err := CountBusinessRowsTx(ctx, q)
	if err != nil {
		return err
	}
	for table, n := range counts {
		if n != 0 {
			return fmt.Errorf("%w: business table %s has %d rows", ErrE2EInitStateInvalid, table, n)
		}
	}
	rows, err := q.QueryContext(ctx, `SELECT id, name FROM roles ORDER BY id`)
	if err != nil {
		return err
	}
	defer rows.Close()
	wantIDs := []int64{1, 2, 3}
	wantNames := []string{"admin", "user", "org_admin"}
	i := 0
	for rows.Next() {
		var id int64
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return err
		}
		if i >= len(wantIDs) || id != wantIDs[i] || name != wantNames[i] {
			return fmt.Errorf("%w: roles seed mismatch", ErrE2EInitStateInvalid)
		}
		i++
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if i != len(wantIDs) {
		return fmt.Errorf("%w: roles seed count=%d", ErrE2EInitStateInvalid, i)
	}
	return nil
}

func e2eReadInitStateRow(ctx context.Context, q DBTX) (state string, protocol, fresh, dbDev, dbIno int64, initialOrg, initialAdmin sql.NullInt64, err error) {
	var count int
	if err = q.QueryRowContext(ctx, `SELECT COUNT(*) FROM e2e_init_state`).Scan(&count); err != nil {
		return "", 0, 0, 0, 0, sql.NullInt64{}, sql.NullInt64{}, err
	}
	if count != 1 {
		return "", 0, 0, 0, 0, sql.NullInt64{}, sql.NullInt64{}, fmt.Errorf("%w: init state rows=%d", ErrE2EInitStateInvalid, count)
	}
	err = q.QueryRowContext(ctx,
		`SELECT state, protocol_version, fresh_bootstrap, db_dev, db_ino, initial_org_id, initial_admin_user_id FROM e2e_init_state WHERE id=1`).
		Scan(&state, &protocol, &fresh, &dbDev, &dbIno, &initialOrg, &initialAdmin)
	if err != nil {
		return "", 0, 0, 0, 0, sql.NullInt64{}, sql.NullInt64{}, err
	}
	if protocol != E2EInitGuardProtocolVersion || fresh != 1 || dbDev <= 0 || dbIno <= 0 {
		return "", 0, 0, 0, 0, sql.NullInt64{}, sql.NullInt64{}, fmt.Errorf("%w: protocol=%d fresh=%d dev=%d ino=%d", ErrE2EInitStateInvalid, protocol, fresh, dbDev, dbIno)
	}
	return state, protocol, fresh, dbDev, dbIno, initialOrg, initialAdmin, nil
}

func e2eValidateClosedDetails(ctx context.Context, q DBTX, orgID, adminID int64) error {
	if orgID <= 0 || adminID <= 0 {
		return fmt.Errorf("%w: closed init missing ids", ErrE2EInitStateInvalid)
	}
	var adminFlag int
	var hash, adminName, adminEmail string
	err := q.QueryRowContext(ctx,
		`SELECT is_platform_admin, COALESCE(password_hash,''), COALESCE(name,''), COALESCE(email,'') FROM users WHERE id=?`, adminID).
		Scan(&adminFlag, &hash, &adminName, &adminEmail)
	if err != nil {
		return fmt.Errorf("%w: initial admin: %v", ErrE2EInitStateInvalid, err)
	}
	if adminFlag != 1 || strings.TrimSpace(hash) == "" || strings.TrimSpace(adminName) == "" || strings.TrimSpace(adminEmail) == "" {
		return fmt.Errorf("%w: initial admin invariants failed", ErrE2EInitStateInvalid)
	}
	var orgName string
	if err := q.QueryRowContext(ctx, `SELECT COALESCE(name,'') FROM orgs WHERE id=?`, orgID).Scan(&orgName); err != nil {
		return fmt.Errorf("%w: initial org: %v", ErrE2EInitStateInvalid, err)
	}
	if strings.TrimSpace(orgName) == "" {
		return fmt.Errorf("%w: initial org name empty", ErrE2EInitStateInvalid)
	}
	var memberCount int
	if err := q.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM user_orgs WHERE user_id=? AND org_id=? AND status='active' AND role IN ('owner','admin')`,
		adminID, orgID).Scan(&memberCount); err != nil {
		return fmt.Errorf("%w: initial membership: %v", ErrE2EInitStateInvalid, err)
	}
	if memberCount != 1 {
		return fmt.Errorf("%w: initial admin membership missing", ErrE2EInitStateInvalid)
	}
	return nil
}

// ValidateClosedInitDataTx 在 Step B 写 CLOSED 前调用：允许 state=INITIALIZING，
// 校验即将写入的单一初始组织/管理员/成员关系。
func ValidateClosedInitDataTx(ctx context.Context, q DBTX) error {
	state, _, _, _, _, _, _, err := e2eReadInitStateRow(ctx, q)
	if err != nil {
		return err
	}
	if state != E2EInitStateInitializing && state != E2EInitStateClosed {
		return fmt.Errorf("%w: state=%s", ErrE2EInitStateInvalid, state)
	}
	u, o, uo, admins, err := InitDataCountsTx(ctx, q)
	if err != nil {
		return err
	}
	if u != 1 || o != 1 || uo != 1 || admins != 1 {
		return fmt.Errorf("%w: init data counts users=%d orgs=%d user_orgs=%d admins=%d",
			ErrE2EInitStateInvalid, u, o, uo, admins)
	}
	var orgID, adminID int64
	if err := q.QueryRowContext(ctx, `SELECT id, is_platform_admin FROM users LIMIT 1`).Scan(&adminID, new(int)); err != nil {
		return err
	}
	if err := q.QueryRowContext(ctx, `SELECT id FROM orgs LIMIT 1`).Scan(&orgID); err != nil {
		return err
	}
	return e2eValidateClosedDetails(ctx, q, orgID, adminID)
}

// ValidateClosedInitTx 在 state 更新为 CLOSED 之后做最终完整性校验。
func ValidateClosedInitTx(ctx context.Context, q DBTX) error {
	state, _, _, _, _, initialOrg, initialAdmin, err := e2eReadInitStateRow(ctx, q)
	if err != nil {
		return err
	}
	if state != E2EInitStateClosed {
		return fmt.Errorf("%w: state=%s want CLOSED", ErrE2EInitStateInvalid, state)
	}
	if !initialOrg.Valid || !initialAdmin.Valid || initialOrg.Int64 <= 0 || initialAdmin.Int64 <= 0 {
		return fmt.Errorf("%w: missing initial ids", ErrE2EInitStateInvalid)
	}
	if err := e2eValidateClosedDetails(ctx, q, initialOrg.Int64, initialAdmin.Int64); err != nil {
		return err
	}
	var version int
	var dirty bool
	if err := q.QueryRowContext(ctx, `SELECT version, dirty FROM schema_migrations`).Scan(&version, &dirty); err != nil {
		return fmt.Errorf("%w: schema_migrations: %v", ErrE2EInitStateInvalid, err)
	}
	if version != E2EMigrationsFinalVersion || dirty {
		return fmt.Errorf("%w: schema version=%d dirty=%v", ErrE2EInitStateInvalid, version, dirty)
	}
	return nil
}

// GetClosedInitSummaryTx 只读返回初始管理员/组织的脱敏摘要（不含 password_hash）。
func GetClosedInitSummaryTx(ctx context.Context, q DBTX) (initialOrgID, initialAdminUserID int64, orgName, adminName, adminEmail string, err error) {
	state, _, _, _, _, initialOrg, initialAdmin, rerr := e2eReadInitStateRow(ctx, q)
	if rerr != nil {
		err = rerr
		return
	}
	if state != E2EInitStateClosed || !initialOrg.Valid || !initialAdmin.Valid {
		err = fmt.Errorf("%w: not CLOSED", ErrE2EInitStateInvalid)
		return
	}
	initialOrgID, initialAdminUserID = initialOrg.Int64, initialAdmin.Int64
	if err = q.QueryRowContext(ctx, `SELECT COALESCE(name,'') FROM orgs WHERE id=?`, initialOrgID).Scan(&orgName); err != nil {
		return
	}
	err = q.QueryRowContext(ctx, `SELECT COALESCE(name,''), COALESCE(email,'') FROM users WHERE id=?`, initialAdminUserID).Scan(&adminName, &adminEmail)
	return
}

// 完整 DBTX 初始化/校验 API（只通过传入 q 访问数据库）。
func (d *DB) FindUserByEmailTx(ctx context.Context, q DBTX, email string) (orgID, userID int64, pwdHash string, isPlatformAdmin bool, role string, exists bool, err error) {
	var isAdmin int
	var orgRole string
	row := q.QueryRowContext(ctx, `
		SELECT uo.org_id, u.id, COALESCE(u.password_hash,''), u.is_platform_admin, uo.role
		FROM users u
		JOIN user_orgs uo ON uo.user_id = u.id AND uo.status = 'active'
		JOIN orgs o ON o.id = uo.org_id
		WHERE lower(u.email) = ?
		ORDER BY uo.id LIMIT 1`, NormalizeEmail(email))
	err = row.Scan(&orgID, &userID, &pwdHash, &isAdmin, &orgRole)
	if err == sql.ErrNoRows {
		return 0, 0, "", false, "", false, nil
	}
	if err != nil {
		return 0, 0, "", false, "", false, err
	}
	return orgID, userID, pwdHash, isAdmin == 1, roleNameFromInternal(isAdmin == 1, orgRole), true, nil
}

func (d *DB) HasAnyUserTx(ctx context.Context, q DBTX) (bool, error) {
	var n int
	if err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&n); err != nil {
		return false, err
	}
	return n > 0, nil
}

func (d *DB) EmailTakenTx(ctx context.Context, q DBTX, email string, excludeUserID int64) (bool, error) {
	var id int64
	err := q.QueryRowContext(ctx, `SELECT id FROM users WHERE lower(email)=? AND id<>?`, NormalizeEmail(email), excludeUserID).Scan(&id)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return id != 0, nil
}

func (d *DB) FindUserIDByNameTx(ctx context.Context, q DBTX, name string) (int64, error) {
	var id int64
	err := q.QueryRowContext(ctx, `SELECT id FROM users WHERE name=?`, name).Scan(&id)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return id, err
}

func (d *DB) FindOrgIDTx(ctx context.Context, q DBTX, name string) (int64, error) {
	return findOrgIDTx(ctx, q, name)
}

func (d *DB) EnsureOrgTx(ctx context.Context, q DBTX, name string) (int64, error) {
	return ensureOrgTx(ctx, q, name)
}

func (d *DB) EnsureUserOrgTx(ctx context.Context, q DBTX, userID, orgID int64, role string) error {
	if _, err := q.ExecContext(ctx,
		`INSERT OR IGNORE INTO user_orgs (user_id, org_id, role, status) VALUES (?, ?, ?, 'active')`,
		userID, orgID, role); err != nil {
		return err
	}
	return d.SeedUserOrgFeaturesTx(ctx, q, userID, orgID)
}

func (d *DB) SeedUserOrgFeaturesTx(ctx context.Context, q DBTX, userID, orgID int64) error {
	return seedUserOrgFeaturesTx(ctx, q, userID, orgID)
}

func (d *DB) CreateUserTx(ctx context.Context, q DBTX, orgID int64, name, email, passwordHash string, roleID int64) (int64, error) {
	return createUserTx(ctx, q, orgID, name, email, passwordHash, roleID)
}

// ValidateClosedInit 运行期使用当前唯一连接执行 CLOSED 完整性复验。
func (d *DB) ValidateClosedInit(ctx context.Context) error {
	return ValidateClosedInitTx(ctx, d.conn)
}

// E2EInitStepA 执行 OPEN→INITIALIZING 的状态 CAS（独立事务提交）。
func (d *DB) E2EInitStepA(ctx context.Context, expectedDev, expectedIno int64) error {
	tx, err := d.conn.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	state, _, _, dbDev, dbIno, _, _, err := e2eReadInitStateRow(ctx, tx)
	if err != nil {
		return err
	}
	if state != E2EInitStateOpen || dbDev != expectedDev || dbIno != expectedIno {
		return fmt.Errorf("%w: state=%s dev=%d ino=%d", ErrE2EInitStateInvalid, state, dbDev, dbIno)
	}
	if err := e2eCheckAllEmptyTx(ctx, tx); err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	res, err := tx.ExecContext(ctx,
		`UPDATE e2e_init_state SET state=?, updated_at=? WHERE id=1 AND state=? AND db_dev=? AND db_ino=?`,
		E2EInitStateInitializing, now, E2EInitStateOpen, expectedDev, expectedIno)
	if err != nil {
		return fmt.Errorf("%w: update state: %v", ErrE2EInitStateInvalid, err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return fmt.Errorf("%w: update affected %d rows", ErrE2EInitConflict, n)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%w: %v", ErrE2ECommitUnknown, err)
	}
	return nil
}

func findOrgIDTx(ctx context.Context, q DBTX, name string) (int64, error) {
	var id int64
	err := q.QueryRowContext(ctx, `SELECT id FROM orgs WHERE name=?`, name).Scan(&id)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return id, err
}

func ensureOrgTx(ctx context.Context, q DBTX, name string) (int64, error) {
	if _, err := q.ExecContext(ctx, `INSERT INTO orgs (name) VALUES (?) ON CONFLICT(name) DO NOTHING`, name); err != nil {
		return 0, err
	}
	return findOrgIDTx(ctx, q, name)
}

func emailTakenTx(ctx context.Context, q DBTX, email string) (bool, error) {
	var n int
	if err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE lower(email)=?`, email).Scan(&n); err != nil {
		return false, err
	}
	return n > 0, nil
}

func seedUserOrgFeaturesTx(ctx context.Context, q DBTX, userID, orgID int64) error {
	const insert = `INSERT OR IGNORE INTO user_org_feature (user_id, org_id, feature_code, enabled) VALUES (?, ?, ?, 1)`
	for _, code := range AllFeatures {
		if _, err := q.ExecContext(ctx, insert, userID, orgID, code); err != nil {
			return err
		}
	}
	return nil
}

func createUserTx(ctx context.Context, q DBTX, orgID int64, name, email, passwordHash string, roleID int64) (int64, error) {
	norm, err := CheckEmail(email)
	if err != nil {
		return 0, err
	}
	if taken, terr := emailTakenTx(ctx, q, norm); terr != nil {
		return 0, terr
	} else if taken {
		return 0, ErrEmailTaken
	}
	isAdmin := 0
	if roleID == RoleIDAdmin {
		isAdmin = 1
	}
	res, err := q.ExecContext(ctx,
		`INSERT INTO users (name, mobile, email, password_hash, is_platform_admin) VALUES (?, NULL, ?, ?, ?)`,
		name, norm, passwordHash, isAdmin)
	if err != nil {
		return 0, err
	}
	userID, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	if _, err := q.ExecContext(ctx,
		`INSERT OR IGNORE INTO user_orgs (user_id, org_id, role, status) VALUES (?, ?, ?, 'active')`,
		userID, orgID, roleToOrgRole(roleID)); err != nil {
		return 0, err
	}
	if err := seedUserOrgFeaturesTx(ctx, q, userID, orgID); err != nil {
		return 0, err
	}
	return userID, nil
}

// E2EInitStepB 在单事务内完成 INITIALIZING→CLOSED：创建初始组织/管理员/成员关系，
// 先校验数据不变量再条件更新状态与初始 ID，最后校验 CLOSED 完整性并提交。
func (d *DB) E2EInitStepB(ctx context.Context, expectedDev, expectedIno int64, orgName, name, email, passwordHash string) (orgID, userID int64, err error) {
	tx, err := d.conn.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return 0, 0, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	state, _, _, dbDev, dbIno, _, _, rerr := e2eReadInitStateRow(ctx, tx)
	if rerr != nil {
		return 0, 0, rerr
	}
	if state != E2EInitStateInitializing || dbDev != expectedDev || dbIno != expectedIno {
		return 0, 0, fmt.Errorf("%w: state=%s dev=%d ino=%d", ErrE2EInitStateInvalid, state, dbDev, dbIno)
	}
	if err := e2eCheckAllEmptyTx(ctx, tx); err != nil {
		return 0, 0, err
	}
	orgID, err = ensureOrgTx(ctx, tx, orgName)
	if err != nil {
		return 0, 0, fmt.Errorf("ensure org: %w", err)
	}
	if orgID <= 0 {
		return 0, 0, fmt.Errorf("%w: org id missing", ErrE2EInitStateInvalid)
	}
	userID, err = createUserTx(ctx, tx, orgID, name, email, passwordHash, RoleIDAdmin)
	if err != nil {
		return 0, 0, fmt.Errorf("create initial admin: %w", err)
	}
	if err := ValidateClosedInitDataTx(ctx, tx); err != nil {
		return 0, 0, err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	res, err := tx.ExecContext(ctx,
		`UPDATE e2e_init_state SET state=?, initial_org_id=?, initial_admin_user_id=?, updated_at=?
		 WHERE id=1 AND state=? AND db_dev=? AND db_ino=?`,
		E2EInitStateClosed, orgID, userID, now, E2EInitStateInitializing, expectedDev, expectedIno)
	if err != nil {
		return 0, 0, fmt.Errorf("%w: update state: %v", ErrE2EInitStateInvalid, err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return 0, 0, fmt.Errorf("%w: update affected %d rows", ErrE2EInitConflict, n)
	}
	if err := ValidateClosedInitTx(ctx, tx); err != nil {
		return 0, 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, 0, fmt.Errorf("%w: %v", ErrE2ECommitUnknown, err)
	}
	return orgID, userID, nil
}
