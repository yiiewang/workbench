package db

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

func hashBytes(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// 构造与当前 embed.FS 等价的可变目录：62 项、31 up.sql、31 down.sql。
func digestTestFS(t *testing.T) fstest.MapFS {
	t.Helper()
	base, err := migrationSchemaDigest(migrationsFS)
	if err != nil {
		t.Fatalf("read embedded migrations: %v", err)
	}
	if len(base.Names) != ExpectedMigrationSchemaUpFiles {
		t.Fatalf("embedded up files = %d, want %d", len(base.Names), ExpectedMigrationSchemaUpFiles)
	}
	files := make(fstest.MapFS, ExpectedMigrationSchemaEntries)
	for i, name := range base.Names {
		data, err := fs.ReadFile(migrationsFS, "migrations/"+name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		if len(data) != base.Sizes[i] {
			t.Fatalf("%s size = %d, want %d", name, len(data), base.Sizes[i])
		}
		files["migrations/"+name] = &fstest.MapFile{Data: append([]byte(nil), data...)}
		down := strings.TrimSuffix(name, ".up.sql") + ".down.sql"
		files["migrations/"+down] = &fstest.MapFile{Data: []byte("-- down\n")}
	}
	return files
}

func TestMigrationSchemaSHA256_FixedVector(t *testing.T) {
	t.Parallel()
	got, err := MigrationSchemaSHA256()
	if err != nil {
		t.Fatalf("MigrationSchemaSHA256: %v", err)
	}
	if len(got.Names) != ExpectedMigrationSchemaUpFiles || len(got.Sizes) != ExpectedMigrationSchemaUpFiles {
		t.Fatalf("up file lists = %d/%d, want %d", len(got.Names), len(got.Sizes), ExpectedMigrationSchemaUpFiles)
	}
	for i, file := range canonicalMigrationSchemaFiles {
		if got.Names[i] != file.name || got.Sizes[i] != file.bytes {
			t.Errorf("file[%d] = %q/%d, want %q/%d", i, got.Names[i], got.Sizes[i], file.name, file.bytes)
		}
	}
	if got.TotalBytes != ExpectedMigrationSchemaBytes {
		t.Errorf("total bytes = %d, want %d", got.TotalBytes, ExpectedMigrationSchemaBytes)
	}
	if got.SHA256 != ExpectedMigrationSchemaSHA256 {
		t.Errorf("schema sha256 = %q, want %q", got.SHA256, ExpectedMigrationSchemaSHA256)
	}
	if got.ManifestSHA256 != ExpectedMigrationManifestSHA256 {
		t.Errorf("manifest sha256 = %q, want %q", got.ManifestSHA256, ExpectedMigrationManifestSHA256)
	}

	if got.SHA256 == got.ManifestSHA256 {
		t.Error("content digest must not equal manifest text digest")
	}
	if hexTextHash := hashBytes(ExpectedMigrationSchemaSHA256); hexTextHash != ConfusableSchemaHexTextSHA256 || hexTextHash == got.SHA256 {
		t.Errorf("hex text sha256 = %q, want distinct %q", hexTextHash, ConfusableSchemaHexTextSHA256)
	}

	// 清单文本、hex 文本再哈希、大小写和空白都不能混入 schema_sha256 列值。
	confusable := []string{
		got.ManifestSHA256,
		hashBytes(ExpectedMigrationSchemaSHA256),
		strings.ToUpper(ExpectedMigrationSchemaSHA256),
		" " + ExpectedMigrationSchemaSHA256,
		ExpectedMigrationSchemaSHA256 + "\n",
		"\"" + ExpectedMigrationSchemaSHA256 + "\"",
	}
	for _, candidate := range confusable {
		variant := got
		variant.SHA256 = candidate
		if err := verifyMigrationSchemaDigest(variant, canonicalMigrationSchemaExpectation); !errors.Is(err, ErrSchemaDigestMismatch) {
			t.Errorf("verify sha256 %q: err = %v, want ErrSchemaDigestMismatch", candidate, err)
		}
	}
}

func TestMigrationSchemaDigest_EmbedFSSource(t *testing.T) {
	t.Parallel()
	entries, err := fs.ReadDir(migrationsFS, "migrations")
	if err != nil {
		t.Fatalf("read embedded dir: %v", err)
	}
	if len(entries) != ExpectedMigrationSchemaEntries {
		t.Fatalf("embedded entries = %d, want %d", len(entries), ExpectedMigrationSchemaEntries)
	}
	up, down := 0, 0
	for i, entry := range entries {
		if i > 0 && entries[i-1].Name() >= entry.Name() {
			t.Fatalf("embed.FS order not basename ascending at %q -> %q", entries[i-1].Name(), entry.Name())
		}
		switch {
		case strings.HasSuffix(entry.Name(), ".up.sql"):
			up++
		case strings.HasSuffix(entry.Name(), ".down.sql"):
			down++
		default:
			t.Fatalf("unexpected embedded file %q", entry.Name())
		}
	}
	if up != ExpectedMigrationSchemaUpFiles || down != ExpectedMigrationSchemaUpFiles {
		t.Fatalf("embedded up/down = %d/%d, want %d/%d", up, down, ExpectedMigrationSchemaUpFiles, ExpectedMigrationSchemaUpFiles)
	}
	if _, err := migrationSchemaDigest(fstest.MapFS{}); !errors.Is(err, ErrSchemaDigestOrderMismatch) {
		t.Errorf("missing migrations dir: err = %v, want ErrSchemaDigestOrderMismatch", err)
	}
}

func TestMigrationSchemaDigest_ConfusableInputsRejected(t *testing.T) {
	t.Parallel()
	name := canonicalMigrationSchemaFiles[0].name
	down := strings.TrimSuffix(name, ".up.sql") + ".down.sql"
	commentedFile := "migrations/" + canonicalMigrationSchemaFiles[6].name // 000007 含 SQL 注释
	otherUp := canonicalMigrationSchemaFiles[1].name

	tests := []struct {
		name    string
		mutate  func(fstest.MapFS)
		wantErr error
	}{
		{
			name: "separator inserted before first file",
			mutate: func(files fstest.MapFS) {
				files["migrations/"+name].Data = append([]byte("\n"), files["migrations/"+name].Data...)
			},
			wantErr: ErrSchemaDigestMismatch,
		},
		{
			name: "trailing newline added",
			mutate: func(files fstest.MapFS) {
				files["migrations/"+name].Data = append(files["migrations/"+name].Data, '\n')
			},
			wantErr: ErrSchemaDigestMismatch,
		},
		{
			name: "trailing newline removed",
			mutate: func(files fstest.MapFS) {
				data := files["migrations/"+name].Data
				if len(data) == 0 || data[len(data)-1] != '\n' {
					panic("fixture must end in newline")
				}
				files["migrations/"+name].Data = data[:len(data)-1]
			},
			wantErr: ErrSchemaDigestMismatch,
		},
		{
			name: "SQL comments stripped",
			mutate: func(files fstest.MapFS) {
				var kept []string
				for _, line := range strings.Split(string(files[commentedFile].Data), "\n") {
					if !strings.HasPrefix(line, "--") {
						kept = append(kept, line)
					}
				}
				files[commentedFile].Data = []byte(strings.Join(kept, "\n"))
			},
			wantErr: ErrSchemaDigestMismatch,
		},
		{
			name: "two file bodies swapped",
			mutate: func(files fstest.MapFS) {
				a := "migrations/" + name
				b := "migrations/" + otherUp
				files[a].Data, files[b].Data = files[b].Data, files[a].Data
			},
			wantErr: ErrSchemaDigestMismatch,
		},
		{
			name: "down.sql body appended to up.sql",
			mutate: func(files fstest.MapFS) {
				files["migrations/"+name].Data = append(files["migrations/"+name].Data, files["migrations/"+down].Data...)
			},
			wantErr: ErrSchemaDigestMismatch,
		},
		{
			name: "extra up.sql entry",
			mutate: func(files fstest.MapFS) {
				files["migrations/000032_extra.up.sql"] = &fstest.MapFile{Data: []byte("-- extra\n")}
			},
			wantErr: ErrSchemaDigestOrderMismatch,
		},
		{
			name: "down.sql counted as up.sql by renaming",
			mutate: func(files fstest.MapFS) {
				delete(files, "migrations/"+down)
				files["migrations/999999_extra.up.sql"] = &fstest.MapFile{Data: []byte("-- down\n")}
			},
			wantErr: ErrSchemaDigestOrderMismatch,
		},
		{
			name: "up.sql missing",
			mutate: func(files fstest.MapFS) {
				delete(files, "migrations/"+name)
			},
			wantErr: ErrSchemaDigestOrderMismatch,
		},
		{
			name: "unexpected directory",
			mutate: func(files fstest.MapFS) {
				files["migrations/nested/file.sql"] = &fstest.MapFile{Data: []byte("-- nested\n")}
			},
			wantErr: ErrSchemaDigestOrderMismatch,
		},
		{
			name: "runtime-provided content of same byte length",
			mutate: func(files fstest.MapFS) {
				key := "migrations/" + name
				files[key].Data = []byte(strings.Repeat("X", len(files[key].Data)))
			},
			wantErr: ErrSchemaDigestMismatch,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			files := digestTestFS(t)
			tc.mutate(files)
			got, err := migrationSchemaDigest(files)
			if tc.wantErr == ErrSchemaDigestOrderMismatch {
				if !errors.Is(err, ErrSchemaDigestOrderMismatch) {
					t.Fatalf("digest err = %v, want ErrSchemaDigestOrderMismatch", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("digest variant: %v", err)
			}
			if got.SHA256 == ExpectedMigrationSchemaSHA256 {
				t.Fatal("variant reproduced canonical sha256; mutation did not change input bytes")
			}
			if err := verifyMigrationSchemaDigest(got, canonicalMigrationSchemaExpectation); !errors.Is(err, tc.wantErr) {
				t.Fatalf("verify variant %q: err = %v, want %v", got.SHA256, err, tc.wantErr)
			}

			// 把变体自身的摘要冒充期望值也必须拒绝：反例同时覆盖实现与校验器。
			want := canonicalMigrationSchemaExpectation
			want.sha256 = got.SHA256
			want.manifestSHA256 = got.ManifestSHA256
			want.totalBytes = got.TotalBytes
			want.files = make([]migrationSchemaFile, len(got.Names))
			for i := range got.Names {
				want.files[i] = migrationSchemaFile{name: got.Names[i], bytes: got.Sizes[i]}
			}
			canonical, err := MigrationSchemaSHA256()
			if err != nil {
				t.Fatalf("canonical digest: %v", err)
			}
			if err := verifyMigrationSchemaDigest(canonical, want); !errors.Is(err, ErrSchemaDigestMismatch) {
				t.Fatalf("canonical digest against variant expectation: err = %v, want ErrSchemaDigestMismatch", err)
			}
		})
	}
}

func TestMigrationSchemaDigest_ExpectationFieldErrors(t *testing.T) {
	t.Parallel()
	got, err := MigrationSchemaSHA256()
	if err != nil {
		t.Fatalf("MigrationSchemaSHA256: %v", err)
	}
	tests := []struct {
		name   string
		mutate func(*MigrationSchemaDigest, *migrationSchemaExpectation)
		want   error
	}{
		{
			name: "wrong name order",
			mutate: func(g *MigrationSchemaDigest, _ *migrationSchemaExpectation) {
				g.Names[0], g.Names[1] = g.Names[1], g.Names[0]
			},
			want: ErrSchemaDigestOrderMismatch,
		},
		{
			name: "missing up file in result",
			mutate: func(g *MigrationSchemaDigest, _ *migrationSchemaExpectation) {
				g.Names = g.Names[:len(g.Names)-1]
			},
			want: ErrSchemaDigestOrderMismatch,
		},
		{
			name: "one file size changed",
			mutate: func(g *MigrationSchemaDigest, _ *migrationSchemaExpectation) {
				g.Sizes[0]++
			},
			want: ErrSchemaDigestMismatch,
		},
		{
			name: "total bytes changed",
			mutate: func(g *MigrationSchemaDigest, _ *migrationSchemaExpectation) {
				g.TotalBytes++
			},
			want: ErrSchemaDigestMismatch,
		},
		{
			name: "manifest digest used as content digest",
			mutate: func(g *MigrationSchemaDigest, _ *migrationSchemaExpectation) {
				g.SHA256 = g.ManifestSHA256
			},
			want: ErrSchemaDigestMismatch,
		},
		{
			name: "hex text digest used as content digest",
			mutate: func(g *MigrationSchemaDigest, _ *migrationSchemaExpectation) {
				g.SHA256 = hashBytes(ExpectedMigrationSchemaSHA256)
			},
			want: ErrSchemaDigestMismatch,
		},
		{
			name: "expectation truncated hex",
			mutate: func(_ *MigrationSchemaDigest, w *migrationSchemaExpectation) {
				w.sha256 = w.sha256[:63]
			},
			want: ErrSchemaDigestMismatch,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			variant := got
			variant.Names = append([]string(nil), got.Names...)
			variant.Sizes = append([]int(nil), got.Sizes...)
			want := canonicalMigrationSchemaExpectation
			want.files = append([]migrationSchemaFile(nil), canonicalMigrationSchemaFiles...)
			tc.mutate(&variant, &want)
			if err := verifyMigrationSchemaDigest(variant, want); !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}

	if !isLowerHex64(ExpectedMigrationSchemaSHA256) {
		t.Fatal("canonical sha256 is not lowercase 64-char hex")
	}
	if isLowerHex64(fmt.Sprintf("%s ", ExpectedMigrationSchemaSHA256)) {
		t.Fatal("isLowerHex64 accepted trailing whitespace")
	}
}
