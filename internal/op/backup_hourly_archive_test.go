package op

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Ink-lotus/octopus-roam/internal/db"
	"github.com/Ink-lotus/octopus-roam/internal/db/integrity"
	"github.com/Ink-lotus/octopus-roam/internal/model"
)

func hourlyArchiveDump(t *testing.T) *model.DBDump {
	t.Helper()
	d := b03Dump(1)
	d.Version = 1003
	d.StatsTotal = []model.StatsTotal{{ID: 1, StatsMetrics: model.StatsMetrics{InputToken: 900}}}
	d.StatsDaily = []model.StatsDaily{{Date: "20261117", StatsMetrics: model.StatsMetrics{InputToken: 600}}}
	d.StatsAPIKey = []model.StatsAPIKey{{APIKeyID: 1, StatsMetrics: model.StatsMetrics{InputToken: 500}}}
	for _, hour := range []int{0, 1, 23, 24, 25, 1145} {
		d.StatsHourly = append(d.StatsHourly, model.StatsHourly{Hour: hour, Date: "20261117", StatsMetrics: model.StatsMetrics{InputToken: 100, InputCost: 0.125}})
	}
	return d
}

func TestHourlyArchiveEncryptedRestoreAndReplay(t *testing.T) {
	if runRetiredSettingsIsolated(t) {
		return
	}
	openRetiredSettingsDatabase(t)
	source := hourlyArchiveDump(t)
	original, _ := json.Marshal(source)
	converted, count, err := ConvertLegacyHourlyBackup(source)
	if err != nil || count != 3 {
		t.Fatal("conversion", count, err)
	}
	after, _ := json.Marshal(source)
	if string(after) != string(original) {
		t.Fatal("conversion mutated source backup")
	}
	if !reflect.DeepEqual(converted.StatsHourly, source.StatsHourly[:3]) || !reflect.DeepEqual(converted.StatsTotal, source.StatsTotal) || !reflect.DeepEqual(converted.StatsDaily, source.StatsDaily) || !reflect.DeepEqual(converted.StatsAPIKey, source.StatsAPIKey) {
		t.Fatal("conversion changed valid statistics")
	}
	if _, err := DBImportIncremental(t.Context(), source); !errors.Is(err, ErrBackupInput) {
		t.Fatal("ordinary import accepted legacy invalid hours", err)
	}
	const password = "synthetic-hourly-archive-password"
	encrypted, err := EncryptBackup(converted, password)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := DecryptBackup(encrypted, password)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if _, err := DBImportIncremental(t.Context(), restored); err != nil {
			t.Fatal(err)
		}
	}
	exported, err := DBExportAll(t.Context())
	if err != nil || len(exported.StatsHourlyArchives) != 3 {
		t.Fatal("archive not in export", err)
	}
	for _, archive := range converted.StatsHourlyArchives {
		found := false
		for _, actual := range exported.StatsHourlyArchives {
			if actual == archive {
				found = true
			}
		}
		if !found {
			t.Fatal("archive altered or lost")
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	emptyPath := filepath.Join(t.TempDir(), "empty-restore.db")
	if err := db.InitDB("sqlite", emptyPath, false); err != nil {
		t.Fatal(err)
	}
	if err := InitCache(); err != nil {
		t.Fatal(err)
	}
	if _, err := DBImportIncremental(t.Context(), exported); err != nil {
		t.Fatal("empty restore", err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if err := db.InitDB("sqlite", emptyPath, false); err != nil {
		t.Fatal(err)
	}
	if err := InitCache(); err != nil {
		t.Fatal(err)
	}
	final, err := DBExportAll(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, pair := range [][2]any{{final.StatsHourlyArchives, exported.StatsHourlyArchives}, {final.StatsHourly, exported.StatsHourly}, {final.StatsTotal, exported.StatsTotal}, {final.StatsDaily, exported.StatsDaily}, {final.StatsAPIKey, exported.StatsAPIKey}, {final.Channels, exported.Channels}, {final.ChannelKeys, exported.ChannelKeys}, {final.Groups, exported.Groups}} {
		if !reflect.DeepEqual(pair[0], pair[1]) {
			t.Fatal("restore or restart changed preserved data")
		}
	}
	report, err := integrity.Audit(t.Context(), "sqlite", emptyPath)
	if err != nil || report.Error() != nil || report.Counts["stats_hourly_archives"] != 3 {
		t.Fatal("archive audit", err, report.Error())
	}
}

func TestHourlyArchiveInvalidInputAndRollback(t *testing.T) {
	if runRetiredSettingsIsolated(t) {
		return
	}
	openRetiredSettingsDatabase(t)
	converted, _, err := ConvertLegacyHourlyBackup(hourlyArchiveDump(t))
	if err != nil {
		t.Fatal(err)
	}
	before := categoryBackupFingerprint(t)
	for _, edit := range []func(*model.DBDump){
		func(d *model.DBDump) { d.StatsHourlyArchives[0].Payload += " " },
		func(d *model.DBDump) { d.StatsHourlyArchives[0].OriginalHour = 0 },
		func(d *model.DBDump) { d.StatsHourlyArchives = append(d.StatsHourlyArchives, d.StatsHourlyArchives[0]) },
		func(d *model.DBDump) { d.Version = 1003 },
		func(d *model.DBDump) {
			d.StatsHourly = append(d.StatsHourly, model.StatsHourly{Hour: 24, Date: "20261117"})
		},
		func(d *model.DBDump) { d.ChannelKeys = nil },
	} {
		d := cloneBackupInput(converted)
		edit(d)
		if _, err := DBImportIncremental(t.Context(), d); !errors.Is(err, ErrBackupInput) {
			t.Fatal("invalid archive accepted", err)
		}
		if categoryBackupFingerprint(t) != before {
			t.Fatal("invalid input wrote data")
		}
	}
	if err := db.GetDB().Exec("CREATE TRIGGER hourly_archive_abort BEFORE INSERT ON stats_hourly_archives BEGIN SELECT RAISE(ABORT, 'synthetic failure'); END").Error; err != nil {
		t.Fatal(err)
	}
	if _, err := DBImportIncremental(t.Context(), converted); err == nil {
		t.Fatal("archive write fault accepted")
	}
	if categoryBackupFingerprint(t) != before {
		t.Fatal("archive failure did not roll back entities and statistics")
	}
	if err := db.GetDB().Exec("DROP TRIGGER hourly_archive_abort").Error; err != nil {
		t.Fatal(err)
	}
	if _, err := DBImportIncremental(t.Context(), converted); err != nil {
		t.Fatal(err)
	}
	if err := db.GetDB().Exec("UPDATE stats_hourly_archives SET payload = 'synthetic corruption'").Error; err != nil {
		t.Fatal(err)
	}
	if _, err := DBExportAll(t.Context()); err == nil {
		t.Fatal("corrupt archive exported successfully")
	}
	if err := statsRefreshCache(t.Context()); err == nil {
		t.Fatal("corrupt archive ignored at startup")
	}
}

func TestHourlyArchiveConversionKeepsIllegalInputRejected(t *testing.T) {
	for _, edit := range []func(*model.DBDump){
		func(d *model.DBDump) { d.StatsHourly[3].Hour = -1 },
		func(d *model.DBDump) { d.StatsHourly[3].Hour = 23 },
		func(d *model.DBDump) { d.StatsHourly[3].Date = "20260230" },
		func(d *model.DBDump) { d.StatsHourly[3].InputToken = -1 },
		func(d *model.DBDump) { d.ChannelKeys = nil },
		func(d *model.DBDump) { d.Product = ""; d.Version = 5 },
		func(d *model.DBDump) { d.Version = 1004 },
	} {
		d := hourlyArchiveDump(t)
		edit(d)
		if _, _, err := ConvertLegacyHourlyBackup(d); err == nil {
			t.Fatal("conversion accepted invalid input")
		}
	}
}

func nativeHourlyArchives(t *testing.T) []model.StatsHourlyArchive {
	t.Helper()
	var archives []model.StatsHourlyArchive
	for _, dialect := range []string{"mysql", "postgres"} {
		types := []string{"bigint", "text", "bigint", "bigint", "double", "double", "bigint", "bigint", "bigint"}
		values := []any{int64(1145), []byte{0, 0xff}, nil, int64(9007199254740993), 0.125, 0.1, int64(7), int64(8), int64(9)}
		if dialect == "postgres" {
			types[4], types[5] = "real", "double precision"
			values[4], values[5] = []byte{0x80, 0, 0, 0}, []byte{0x7f, 0xf8, 0, 0, 0, 0, 0, 0x45}
		}
		cells := make([]model.HourlyArchiveCell, len(values))
		for i, column := range model.HourlyArchiveColumns() {
			var err error
			cells[i], err = model.NewServerHourlyArchiveCell(dialect+"-migration-18", column, types[i], values[i])
			if err != nil {
				t.Fatal(err)
			}
		}
		archive, err := model.NewHourlyArchive(dialect+"-migration-18", cells)
		if err != nil || archive.Format != 2 {
			t.Fatal("native archive fixture", err)
		}
		archives = append(archives, archive)
	}
	return archives
}

func TestHourlyArchiveFeatureVersionsAndReplay(t *testing.T) {
	for _, format := range []string{"format1", "format2", "both"} {
		for _, feature := range []string{"legacy", "key-cooldown", "webhook", "merge-v1-path", "gemini-channel", "gemini-grant", "all"} {
			t.Run(format+"/"+feature, func(t *testing.T) {
				if runRetiredSettingsIsolated(t) {
					return
				}
				openRetiredSettingsDatabase(t)
				source, _, err := ConvertLegacyHourlyBackup(hourlyArchiveDump(t))
				if err != nil {
					t.Fatal(err)
				}
				wantVersion := 1004
				if format == "format2" {
					source.StatsHourlyArchives = nil
				}
				if format != "format1" {
					source.StatsHourlyArchives = append(source.StatsHourlyArchives, nativeHourlyArchives(t)...)
					wantVersion = 1005
				}
				channel := &source.Channels[0]
				channel.CooldownRules = []model.CooldownRule{}
				if feature == "key-cooldown" || feature == "all" {
					channel.CooldownRules = append(channel.CooldownRules, model.CooldownRule{ErrorCode: "429", CooldownSeconds: 120, Scope: model.CooldownScopeKey})
					wantVersion = 1006
				}
				if feature == "webhook" || feature == "all" {
					channel.CooldownRules = append(channel.CooldownRules, model.CooldownRule{ErrorCode: "503", CooldownSeconds: 60, Scope: model.CooldownScopeModel, NotifyWebhook: true})
					wantVersion = 1006
				}
				if feature == "merge-v1-path" || feature == "all" {
					channel.MergeV1Path = true
					wantVersion = 1007
				}
				if feature == "gemini-channel" || feature == "all" {
					channel.AllowedProtocols |= model.ProtocolGeminiContents
					wantVersion = 1008
				}
				if feature == "gemini-grant" || feature == "all" {
					source.ChannelGrants[0].Protocols |= model.ProtocolGeminiContents
					wantVersion = 1008
				}
				source.Version = wantVersion
				// Seed valid persisted archives independently of the importer so an
				// import failure cannot mask the original export failure.
				archives := source.StatsHourlyArchives
				source.StatsHourlyArchives = nil
				b03Import(t, source)
				if err := db.GetDB().Create(&archives).Error; err != nil {
					t.Fatal(err)
				}
				exported, err := DBExportAll(t.Context())
				if err != nil {
					t.Fatal("export with hourly archives", err)
				}
				if exported.Version != wantVersion || len(exported.StatsHourlyArchives) != len(archives) {
					t.Fatalf("export version/count = %d/%d, want %d/%d", exported.Version, len(exported.StatsHourlyArchives), wantVersion, len(archives))
				}
				for _, archive := range archives {
					if !slices.Contains(exported.StatsHourlyArchives, archive) {
						t.Fatal("export altered archive content or identity")
					}
				}
				if exported.Channels[0].AllowedProtocols != channel.AllowedProtocols || exported.Channels[0].MergeV1Path != channel.MergeV1Path || !reflect.DeepEqual(exported.Channels[0].CooldownRules, channel.CooldownRules) || !reflect.DeepEqual(exported.ChannelGrants, source.ChannelGrants) {
					t.Fatal("export changed feature configuration")
				}
				const password = "synthetic-hourly-feature-password"
				encrypted, err := EncryptBackup(exported, password)
				if err != nil {
					t.Fatal(err)
				}
				restored, err := DecryptBackup(encrypted, password)
				if err != nil {
					t.Fatal(err)
				}
				emptyPath := openRetiredSettingsDatabase(t)
				for range 2 {
					if _, err := DBImportIncremental(t.Context(), restored); err != nil {
						t.Fatal("restore/replay with hourly archives", err)
					}
				}
				if err := db.Close(); err != nil {
					t.Fatal(err)
				}
				if err := db.InitDB("sqlite", emptyPath, false); err != nil {
					t.Fatal(err)
				}
				if err := InitCache(); err != nil {
					t.Fatal(err)
				}
				final, err := DBExportAll(t.Context())
				if err != nil {
					t.Fatal(err)
				}
				exported.ExportedAt, final.ExportedAt = time.Time{}, time.Time{}
				if !reflect.DeepEqual(exported, final) {
					t.Fatal("encrypted restore, replay or restart changed the backup")
				}
			})
		}
	}
}

func TestHourlyArchiveGeminiInvalidInputAndRollback(t *testing.T) {
	if runRetiredSettingsIsolated(t) {
		return
	}
	openRetiredSettingsDatabase(t)
	b03Import(t, b03Dump(100))
	source, _, err := ConvertLegacyHourlyBackup(hourlyArchiveDump(t))
	if err != nil {
		t.Fatal(err)
	}
	source.StatsHourlyArchives = append(source.StatsHourlyArchives, nativeHourlyArchives(t)...)
	source.Version = 1008
	source.Channels[0].AllowedProtocols |= model.ProtocolGeminiContents
	source.ChannelGrants[0].Protocols |= model.ProtocolGeminiContents
	before := categoryBackupFingerprint(t)
	assertRejected := func(t *testing.T, input *model.DBDump, reason string) {
		t.Helper()
		published := false
		_, err := DBImportIncrementalAndPublish(t.Context(), input, func() { published = true })
		if !errors.Is(err, ErrBackupInput) || !strings.Contains(err.Error(), reason) {
			t.Fatalf("expected input rejection containing %q, got %v", reason, err)
		}
		if published || categoryBackupFingerprint(t) != before {
			t.Fatal("rejected import changed existing data or published success")
		}
	}
	for _, tc := range []struct {
		name, reason string
		edit         func(*model.DBDump)
	}{
		{"unknown-product", "product", func(d *model.DBDump) { d.Product = "foreign-product" }},
		{"unknown-version", "unsupported", func(d *model.DBDump) { d.Version = 1009 }},
		{"upstream-archives", "stats_hourly_archives", func(d *model.DBDump) { d.Product, d.Version = "", 5 }},
		{"format2-minimum", "1005", func(d *model.DBDump) { d.Version = 1004 }},
		{"corrupt-format1", "invalid or duplicate", func(d *model.DBDump) { d.StatsHourlyArchives[0].Payload += " " }},
		{"corrupt-format2", "invalid or duplicate", func(d *model.DBDump) { d.StatsHourlyArchives[3].Payload += " " }},
		{"duplicate-format1", "invalid or duplicate", func(d *model.DBDump) { d.StatsHourlyArchives = append(d.StatsHourlyArchives, d.StatsHourlyArchives[0]) }},
		{"duplicate-format2", "invalid or duplicate", func(d *model.DBDump) { d.StatsHourlyArchives = append(d.StatsHourlyArchives, d.StatsHourlyArchives[3]) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := cloneBackupInput(source)
			tc.edit(d)
			assertRejected(t, d, tc.reason)
		})
	}
	for version := 1000; version < 1008; version++ {
		for _, field := range []string{"channel", "grant"} {
			t.Run(fmt.Sprintf("legacy-%d-%s", version, field), func(t *testing.T) {
				d := b03Dump(1)
				d.Version = version
				if field == "channel" {
					d.Channels[0].AllowedProtocols |= model.ProtocolGeminiContents
				} else {
					d.ChannelGrants[0].Protocols |= model.ProtocolGeminiContents
				}
				if err := validateBackupFeatureFields(d); err == nil || !strings.Contains(err.Error(), "Gemini") {
					t.Fatal("legacy content version did not reject Gemini bits", err)
				}
				assertRejected(t, d, "invalid backup feature configuration")
			})
		}
	}
	if err := db.GetDB().Exec("CREATE TRIGGER hourly_gemini_abort BEFORE INSERT ON stats_hourly_archives BEGIN SELECT RAISE(ABORT, 'synthetic failure'); END").Error; err != nil {
		t.Fatal(err)
	}
	published := false
	if _, err := DBImportIncrementalAndPublish(t.Context(), source, func() { published = true }); !errors.Is(err, ErrBackupWrite) {
		t.Fatal("expected archive write failure after validation", err)
	}
	if published || categoryBackupFingerprint(t) != before {
		t.Fatal("archive write failure did not roll back or published success")
	}
	if err := db.GetDB().Exec("DROP TRIGGER hourly_gemini_abort").Error; err != nil {
		t.Fatal(err)
	}
	if _, err := DBImportIncrementalAndPublish(t.Context(), source, func() { published = true }); err != nil || !published {
		t.Fatal("valid 1008 archive import did not recover after rollback", err)
	}
	if err := db.GetDB().Exec("UPDATE stats_hourly_archives SET payload = 'synthetic corruption'").Error; err != nil {
		t.Fatal(err)
	}
	if _, err := DBExportAll(t.Context()); err == nil {
		t.Fatal("corrupt 1008 archive exported successfully")
	}
}
