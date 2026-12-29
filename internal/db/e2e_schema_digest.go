package db

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"
)

// schema_sha256 的固定向量来自 Stage 10.1A-2 设计 §5.1.2.8.1。
// 新增或改写 migration 时，必须重新计算这些常量并重新审查设计合同。
const (
	ExpectedMigrationSchemaEntries  = 76
	ExpectedMigrationSchemaUpFiles  = 38
	ExpectedMigrationSchemaBytes    = 38881
	ExpectedMigrationSchemaSHA256   = "73d27c4f34cb9d81f535e060016bb0ba43048f2ecf1ecaa324d2403e90437d4b"
	ExpectedMigrationManifestSHA256 = "395c3adf14a1dc0b65f60b425b1fd29529b601b4f0f67d5cf9e2dc49213cd356"
	ConfusableSchemaHexTextSHA256   = "28f93b264f5054cd7bb3cb1c54ec37ddd27b5d5d1b37121e903ee3e183327b84"
)

var (
	// ErrSchemaDigestOrderMismatch 表示 embed.FS 的目录项或 up.sql 名称序列不符合固定清单。
	ErrSchemaDigestOrderMismatch = errors.New("schema_digest_order_mismatch")
	// ErrSchemaDigestMismatch 表示字节数、清单摘要、全量 SQL 摘要或列值不符合规范。
	ErrSchemaDigestMismatch = errors.New("schema_sha256_mismatch")
)

type migrationSchemaFile struct {
	name  string
	bytes int
}

// 固定 basename 字典序与每个文件的字节数。<basename> <bytes>\n 文本摘要为
// ExpectedMigrationManifestSHA256；它只用于核对清单，不是 schema_sha256 列值。
var canonicalMigrationSchemaFiles = []migrationSchemaFile{
	{"000001_core.up.sql", 3418},
	{"000002_tasks.up.sql", 947},
	{"000003_files_rag.up.sql", 1179},
	{"000004_ai_sessions.up.sql", 1632},
	{"000005_pipeline_runs.up.sql", 608},
	{"000006_jobs.up.sql", 2210},
	{"000007_session_summary.up.sql", 462},
	{"000008_task_tags.up.sql", 287},
	{"000009_task_reminders.up.sql", 396},
	{"000010_inbox_audit.up.sql", 2169},
	{"000011_task_repeat.up.sql", 361},
	{"000012_audit_scope.up.sql", 708},
	{"000013_audit_target_label.up.sql", 461},
	{"000014_task_parent.up.sql", 473},
	{"000015_research.up.sql", 1345},
	{"000016_state.up.sql", 1453},
	{"000017_drop_research.up.sql", 794},
	{"000018_global_daily_summary_email.up.sql", 1207},
	{"000019_task_completed_at.up.sql", 820},
	{"000020_restore_session_messages.up.sql", 782},
	{"000021_memories.up.sql", 1230},
	{"000022_drop_job_state_content.up.sql", 318},
	{"000023_users_email_key.up.sql", 521},
	{"000024_task_cc.up.sql", 273},
	{"000025_users_nickname.up.sql", 225},
	{"000026_contact_nickname_prefix.up.sql", 335},
	{"000027_mail_logs.up.sql", 1051},
	{"000028_inbox_archive.up.sql", 786},
	{"000029_inbox_outcome.up.sql", 1358},
	{"000030_ai_runs_session.up.sql", 457},
	{"000031_user_org_feature_task_email.up.sql", 421},
	{"000032_execution_events.up.sql", 1778},
	{"000033_workspace_artifacts.up.sql", 1590},
	{"000034_workflow_versioning.up.sql", 1347},
	{"000035_domain_events.up.sql", 793},
	{"000036_workspace_profiles.up.sql", 895},
	{"000037_plugins.up.sql", 800},
	{"000038_business_objects.up.sql", 2991},
}

// MigrationSchemaDigest 是一次摘要计算的可核对结果，不含 SQL 原文。
type MigrationSchemaDigest struct {
	Names          []string
	Sizes          []int
	TotalBytes     int
	SHA256         string
	ManifestSHA256 string
}

type migrationSchemaExpectation struct {
	files          []migrationSchemaFile
	totalBytes     int
	sha256         string
	manifestSHA256 string
}

var canonicalMigrationSchemaExpectation = migrationSchemaExpectation{
	files:          canonicalMigrationSchemaFiles,
	totalBytes:     ExpectedMigrationSchemaBytes,
	sha256:         ExpectedMigrationSchemaSHA256,
	manifestSHA256: ExpectedMigrationManifestSHA256,
}

// MigrationSchemaSHA256 从本包 //go:embed 的 migrationsFS 重算全量 up.sql 摘要，
// 并与固定向量精确比较。它是纯函数：不读运行时磁盘、不打开 SQLite、不写状态。
// 未来的 BootstrapFresh 与 OPEN/CLOSED 启动校验应复用此函数判断 schema 身份。
func MigrationSchemaSHA256() (MigrationSchemaDigest, error) {
	got, err := migrationSchemaDigest(migrationsFS)
	if err != nil {
		return MigrationSchemaDigest{}, err
	}
	if err := verifyMigrationSchemaDigest(got, canonicalMigrationSchemaExpectation); err != nil {
		return MigrationSchemaDigest{}, err
	}
	return got, nil
}

// migrationSchemaDigest 读取 source 的 migrations 子目录；生产入口固定传 migrationsFS，
// 测试用 fstest.MapFS 注入反例。集合/顺序错误与字节/摘要错误分别 fail closed。
func migrationSchemaDigest(source fs.FS) (MigrationSchemaDigest, error) {
	entries, err := fs.ReadDir(source, "migrations")
	if err != nil {
		return MigrationSchemaDigest{}, fmt.Errorf("%w: read migrations: %v", ErrSchemaDigestOrderMismatch, err)
	}
	if len(entries) != ExpectedMigrationSchemaEntries {
		return MigrationSchemaDigest{}, fmt.Errorf("%w: entries = %d, want %d", ErrSchemaDigestOrderMismatch, len(entries), ExpectedMigrationSchemaEntries)
	}

	upEntries := make([]fs.DirEntry, 0, ExpectedMigrationSchemaUpFiles)
	for _, entry := range entries {
		if entry.IsDir() {
			return MigrationSchemaDigest{}, fmt.Errorf("%w: unexpected directory %q", ErrSchemaDigestOrderMismatch, entry.Name())
		}
		switch {
		case strings.HasSuffix(entry.Name(), ".up.sql"):
			upEntries = append(upEntries, entry)
		case strings.HasSuffix(entry.Name(), ".down.sql"):
			// down.sql 只参与 76 项目录项计数，不进入 SQL 拼接。
		default:
			return MigrationSchemaDigest{}, fmt.Errorf("%w: unexpected migration file %q", ErrSchemaDigestOrderMismatch, entry.Name())
		}
	}
	if len(upEntries) != ExpectedMigrationSchemaUpFiles {
		return MigrationSchemaDigest{}, fmt.Errorf("%w: up files = %d, want %d", ErrSchemaDigestOrderMismatch, len(upEntries), ExpectedMigrationSchemaUpFiles)
	}
	// embed.FS 与 io/fs 已按文件名排序；再按 basename 显式排序，让固定顺序不依赖调用方。
	sort.Slice(upEntries, func(i, j int) bool { return upEntries[i].Name() < upEntries[j].Name() })

	result := MigrationSchemaDigest{
		Names: make([]string, 0, len(upEntries)),
		Sizes: make([]int, 0, len(upEntries)),
	}
	content := sha256.New()
	manifest := sha256.New()
	for _, entry := range upEntries {
		name := entry.Name()
		data, err := fs.ReadFile(source, "migrations/"+name)
		if err != nil {
			return MigrationSchemaDigest{}, fmt.Errorf("%w: read %s: %v", ErrSchemaDigestMismatch, name, err)
		}
		if _, err := content.Write(data); err != nil {
			return MigrationSchemaDigest{}, fmt.Errorf("%w: hash %s: %v", ErrSchemaDigestMismatch, name, err)
		}
		fmt.Fprintf(manifest, "%s %d\n", name, len(data))
		result.Names = append(result.Names, name)
		result.Sizes = append(result.Sizes, len(data))
		result.TotalBytes += len(data)
	}
	result.SHA256 = hex.EncodeToString(content.Sum(nil))
	result.ManifestSHA256 = hex.EncodeToString(manifest.Sum(nil))
	return result, nil
}

// verifyMigrationSchemaDigest 先核对集合与名称序列，再核对字节、清单摘要和全量 SQL 摘要。
// 摘要列值必须是精确的小写 64 位 hex；不 trim、不规范化、不接受 hex 文本再哈希。
func verifyMigrationSchemaDigest(got MigrationSchemaDigest, want migrationSchemaExpectation) error {
	if len(got.Names) != len(want.files) || len(got.Sizes) != len(want.files) {
		return fmt.Errorf("%w: up files = %d/%d, want %d", ErrSchemaDigestOrderMismatch, len(got.Names), len(got.Sizes), len(want.files))
	}
	for i, file := range want.files {
		if got.Names[i] != file.name {
			return fmt.Errorf("%w: name[%d] = %q, want %q", ErrSchemaDigestOrderMismatch, i, got.Names[i], file.name)
		}
	}
	if got.TotalBytes != want.totalBytes {
		return fmt.Errorf("%w: total bytes = %d, want %d", ErrSchemaDigestMismatch, got.TotalBytes, want.totalBytes)
	}
	for i, file := range want.files {
		if got.Sizes[i] != file.bytes {
			return fmt.Errorf("%w: bytes[%s] = %d, want %d", ErrSchemaDigestMismatch, got.Names[i], got.Sizes[i], file.bytes)
		}
	}
	if got.ManifestSHA256 != want.manifestSHA256 {
		return fmt.Errorf("%w: manifest sha256 = %q, want %q", ErrSchemaDigestMismatch, got.ManifestSHA256, want.manifestSHA256)
	}
	if !isLowerHex64(got.SHA256) || got.SHA256 != want.sha256 {
		return fmt.Errorf("%w: sha256 = %q, want %q", ErrSchemaDigestMismatch, got.SHA256, want.sha256)
	}
	return nil
}

func isLowerHex64(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, c := range s {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}
