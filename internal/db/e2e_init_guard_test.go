package db

import (
	"context"
	"database/sql"
	"errors"
	"testing"
)

func TestE2EInitStepAB(t *testing.T) {
	opts := e2eTestArgs(t, 0)
	d, _, err := OpenE2EFresh(opts)
	if err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	defer d.Close()
	ctx := context.Background()

	if err := d.E2EInitStepA(ctx, opts.ExpectedDBDev, opts.ExpectedDBIno); err != nil {
		t.Fatalf("StepA: %v", err)
	}
	if err := d.ValidateClosedInit(ctx); err == nil {
		t.Fatal("INITIALIZING must not pass ValidateClosedInit")
	}
	orgID, userID, err := d.E2EInitStepB(ctx, opts.ExpectedDBDev, opts.ExpectedDBIno, "Acme", "Admin", "admin@example.com", "bcrypt-hash")
	if err != nil {
		t.Fatalf("StepB: %v", err)
	}
	if orgID <= 0 || userID <= 0 {
		t.Fatalf("ids = %d/%d", orgID, userID)
	}
	if err := d.ValidateClosedInit(ctx); err != nil {
		t.Fatalf("ValidateClosedInit: %v", err)
	}
	gotOrg, gotAdmin, orgName, adminName, adminEmail, err := GetClosedInitSummaryTx(ctx, d.conn)
	if err != nil {
		t.Fatalf("summary: %v", err)
	}
	if gotOrg != orgID || gotAdmin != userID || orgName != "Acme" || adminName != "Admin" || adminEmail != "admin@example.com" {
		t.Fatalf("summary mismatch: %d/%d %q %q %q", gotOrg, gotAdmin, orgName, adminName, adminEmail)
	}
	if err := d.E2EInitStepA(ctx, opts.ExpectedDBDev, opts.ExpectedDBIno); !errors.Is(err, ErrE2EInitStateInvalid) {
		t.Fatalf("second StepA err = %v, want state invalid", err)
	}

	// 关闭后按 CLOSED 重新打开仍通过完整校验
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	d2, info, err := OpenE2EVerified(opts)
	if err != nil {
		t.Fatalf("reopen CLOSED after StepB: %v", err)
	}
	defer d2.Close()
	if info.State != E2EInitStateClosed {
		t.Fatalf("state = %s, want CLOSED", info.State)
	}
	if err := d2.ValidateClosedInit(ctx); err != nil {
		t.Fatalf("reopened ValidateClosedInit: %v", err)
	}
}

func TestE2EInitStepBRequiresInitializing(t *testing.T) {
	opts := e2eTestArgs(t, 0)
	d, _, err := OpenE2EFresh(opts)
	if err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	defer d.Close()
	ctx := context.Background()
	if _, _, err := d.E2EInitStepB(ctx, opts.ExpectedDBDev, opts.ExpectedDBIno, "Acme", "Admin", "a@b.test", "hash"); !errors.Is(err, ErrE2EInitStateInvalid) {
		t.Fatalf("StepB on OPEN err = %v, want state invalid", err)
	}
}

func TestE2EInitTxHelpers(t *testing.T) {
	opts := e2eTestArgs(t, 0)
	d, _, err := OpenE2EFresh(opts)
	if err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	defer d.Close()
	ctx := context.Background()
	if err := d.E2EInitStepA(ctx, opts.ExpectedDBDev, opts.ExpectedDBIno); err != nil {
		t.Fatalf("StepA: %v", err)
	}
	orgID, userID, err := d.E2EInitStepB(ctx, opts.ExpectedDBDev, opts.ExpectedDBIno, "Acme", "Admin", "admin@example.com", "hash")
	if err != nil {
		t.Fatalf("StepB: %v", err)
	}
	tx, err := d.conn.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if has, err := d.HasAnyUserTx(ctx, tx); err != nil || !has {
		t.Fatalf("HasAnyUserTx = %v/%v", has, err)
	}
	gotOrg, gotUser, hash, isAdmin, role, exists, err := d.FindUserByEmailTx(ctx, tx, "ADMIN@example.com")
	if err != nil || !exists || gotOrg != orgID || gotUser != userID || hash != "hash" || !isAdmin || role != "admin" {
		t.Fatalf("FindUserByEmailTx = %d/%d/%q/%v/%q/%v/%v", gotOrg, gotUser, hash, isAdmin, role, exists, err)
	}
	if taken, err := d.EmailTakenTx(ctx, tx, "admin@example.com", 0); err != nil || !taken {
		t.Fatalf("EmailTakenTx = %v/%v", taken, err)
	}
	if id, err := d.FindUserIDByNameTx(ctx, tx, "Admin"); err != nil || id != userID {
		t.Fatalf("FindUserIDByNameTx = %d/%v", id, err)
	}
	if id, err := d.FindOrgIDTx(ctx, tx, "Acme"); err != nil || id != orgID {
		t.Fatalf("FindOrgIDTx = %d/%v", id, err)
	}
}

func TestE2EConnBeginTxIsImmediate(t *testing.T) {
	opts := e2eTestArgs(t, 0)
	d, _, err := OpenE2EFresh(opts)
	if err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	defer d.Close()
	ctx := context.Background()

	tx, err := d.conn.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	defer tx.Rollback()

	raw, err := sql.Open("sqlite3", "file:"+opts.DBPath+"?mode=rw&_busy_timeout=100")
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	if _, err := raw.ExecContext(ctx, `INSERT INTO app_secrets(key, value) VALUES('probe', 'x')`); err == nil {
		t.Fatal("second writer succeeded while immediate tx held; _txlock=immediate not effective")
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if _, err := raw.ExecContext(ctx, `INSERT INTO app_secrets(key, value) VALUES('probe', 'x')`); err != nil {
		t.Fatalf("write after rollback failed: %v", err)
	}
}
