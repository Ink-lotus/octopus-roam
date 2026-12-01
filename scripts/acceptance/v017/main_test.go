package main

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Ink-lotus/octopus-roam/internal/db"
	"github.com/Ink-lotus/octopus-roam/internal/db/integrity"
	"github.com/Ink-lotus/octopus-roam/internal/model"
	"github.com/Ink-lotus/octopus-roam/internal/op"
)

// This uses the actual import/export validation on temporary SQLite databases.
// It checks synthetic fixture legality, not any released executable or upgrade.
func TestFixturesAcceptedByImporterAndReplayed(t *testing.T) {
	files, err := inputs()
	if err != nil {
		t.Fatal(err)
	}
	for name, raw := range files {
		t.Run(name, func(t *testing.T) {
			if err := db.InitDB("sqlite", filepath.Join(t.TempDir(), "fixture.db"), false); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := db.Close(); err != nil {
					t.Error(err)
				}
			})
			if err := op.InitCache(); err != nil {
				t.Fatal(err)
			}
			var first []byte
			for attempt := 0; attempt < 2; attempt++ {
				var input model.DBDump
				if err := json.Unmarshal(raw, &input); err != nil {
					t.Fatal(err)
				}
				if _, err := op.DBImportIncremental(t.Context(), &input); err != nil {
					t.Fatal(err)
				}
				actual, err := op.DBExportAll(t.Context())
				if err != nil {
					t.Fatal(err)
				}
				want := 1004
				if input.Version >= 1005 {
					want = input.Version
				}
				if actual.Version != want {
					t.Fatalf("export version %d, want %d", actual.Version, want)
				}
				archiveMap := func(rows []model.StatsHourlyArchive) map[string]model.StatsHourlyArchive {
					result := map[string]model.StatsHourlyArchive{}
					for _, row := range rows {
						result[row.ID] = row
					}
					return result
				}
				if !reflect.DeepEqual(archiveMap(input.StatsHourlyArchives), archiveMap(actual.StatsHourlyArchives)) {
					t.Fatal("archive bytes changed")
				}
				if input.Channels[0].MergeV1Path != actual.Channels[0].MergeV1Path || input.Channels[0].AllowedProtocols != actual.Channels[0].AllowedProtocols {
					t.Fatal("path/protocol changed")
				}
				actual.ExportedAt = input.ExportedAt
				encoded, err := json.Marshal(actual)
				if err != nil {
					t.Fatal(err)
				}
				if attempt == 0 {
					first = encoded
				} else if !bytes.Equal(first, encoded) {
					t.Fatal("replay changed persisted dump")
				}
			}
		})
	}
}

func TestInspectActualEncryptedBackupPreservesInnerDump(t *testing.T) {
	for _, version := range []int{1005, 1006, 1007, 1008} {
		dump, err := fixture(version, "both")
		if err != nil {
			t.Fatal(err)
		}
		password := "synthetic-inspection-password"
		encrypted, err := op.EncryptBackup(dump, password)
		if err != nil {
			t.Fatal(err)
		}
		request, err := json.Marshal(map[string]any{"password": password, "backup": json.RawMessage(encrypted)})
		if err != nil {
			t.Fatal(err)
		}
		var output bytes.Buffer
		if err := inspectBackup(bytes.NewReader(request), &output); err != nil {
			t.Fatal(err)
		}
		var actual model.DBDump
		if err := json.Unmarshal(output.Bytes(), &actual); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(dump, &actual) {
			t.Fatalf("inner version %d, entities, or archive bit patterns changed", version)
		}
		for _, invalid := range []map[string]any{
			{"password": "wrong-synthetic-password", "backup": json.RawMessage(encrypted)},
			{"password": password, "backup": dump},
			{"password": password, "backup": map[string]any{"version": 1}},
			{"password": password, "backup": json.RawMessage(encrypted), "unexpected": true},
		} {
			raw, err := json.Marshal(invalid)
			if err != nil {
				t.Fatal(err)
			}
			output.Reset()
			if err := inspectBackup(bytes.NewReader(raw), &output); err == nil || output.Len() != 0 {
				t.Fatal("invalid backup emitted plaintext or was accepted")
			}
		}
		output.Reset()
		if err := inspectBackup(strings.NewReader(string(request)+"{}"), &output); err == nil || output.Len() != 0 {
			t.Fatal("multiple request objects were accepted")
		}
	}
}

func TestFixtureFeatureBoundariesAndNativeArchiveRoundTrip(t *testing.T) {
	files, err := inputs()
	if err != nil {
		t.Fatal(err)
	}
	for name, raw := range files {
		t.Run(name, func(t *testing.T) {
			var d model.DBDump
			if err := json.Unmarshal(raw, &d); err != nil {
				t.Fatal(err)
			}
			if issues := integrity.Inspect(&d); len(issues) != 0 {
				t.Fatal(issues)
			}
			c := d.Channels[0]
			if (len(c.CooldownRules) > 0) != (d.Version >= 1001) || c.StripResponsesHistory != (d.Version >= 1002) || c.CustomHeaderModelOnly != (d.Version >= 1003) {
				t.Fatal("historical fixture has features outside its contract")
			}
			for _, rule := range c.CooldownRules {
				if (rule.Scope == model.CooldownScopeKey || rule.NotifyWebhook) != (d.Version >= 1006) {
					t.Fatal("extended cooldown was relabelled as an old content version")
				}
			}
			if c.MergeV1Path && d.Version < 1007 {
				t.Fatal("path feature below 1007")
			}
			gemini := c.AllowedProtocols&model.ProtocolGeminiContents != 0
			for _, grant := range d.ChannelGrants {
				gemini = gemini || grant.Protocols&model.ProtocolGeminiContents != 0
			}
			if gemini != (d.Version == 1008) {
				t.Fatal("Gemini version boundary differs")
			}
			if d.Version == 1007 && !c.MergeV1Path {
				t.Fatal("1007 requires real path feature")
			}
			for _, a := range d.StatsHourlyArchives {
				if err := a.Validate(); err != nil {
					t.Fatal(err)
				}
				var cells []model.HourlyArchiveCell
				if err := json.Unmarshal([]byte(a.Payload), &cells); err != nil || cells[2].Type != "null" || cells[5].Value != "8000000000000000" {
					t.Fatal("NULL or negative zero evidence was lost", err)
				}
				if a.Source == "postgres-migration-18" && (cells[4].Type != "real32" || cells[4].Value != "3dcccccd") {
					t.Fatal("PostgreSQL REAL evidence changed")
				}
			}
			encoded, err := json.Marshal(d)
			if err != nil {
				t.Fatal(err)
			}
			var restored model.DBDump
			if err := json.Unmarshal(encoded, &restored); err != nil || !reflect.DeepEqual(d.StatsHourlyArchives, restored.StatsHourlyArchives) {
				t.Fatal("archive round trip changed evidence", err)
			}
		})
	}
}

func TestGeneratorRefusesExistingOutputAndAlteredFixtures(t *testing.T) {
	parent := t.TempDir()
	path := parent + "/new"
	if err := run(path, false); err != nil {
		t.Fatal(err)
	}
	if err := run(path, true); err != nil {
		t.Fatal(err)
	}
	if err := run(path, false); err == nil {
		t.Fatal("generator overwrote existing evidence")
	}
	if _, err := fixture(1004, "both"); err == nil {
		t.Fatal("format 2 archive was relabelled as 1004")
	}
	if _, err := fixture(1009, "none"); err == nil {
		t.Fatal("unknown content version accepted")
	}
}
