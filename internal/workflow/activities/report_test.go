// SPDX-FileCopyrightText: 2026 Artefactual Systems Limited
// SPDX-License-Identifier: Apache-2.0

package activities

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	temporalsdk_testsuite "go.temporal.io/sdk/testsuite"
	"gocloud.dev/blob/memblob"

	"github.com/jraddaoui/provenant-passage/internal/aips"
)

const conversionEvent = `{
  "schemaVersion": "0.1",
  "profile": "b",
  "eventType": "ingestion",
  "eventIdentifier": {"identifierType": "UUID", "identifierValue": "43b780d9-2595-8874-ae15-a1b7db4704ea"},
  "eventOutcome": "success",
  "eventDateTime": "2026-11-27T19:23:36Z",
  "source": {
    "name": "ITEM_2429-43473.zip-8fe86792-5fbe-428a-ac31-8b4d99117494.7z",
    "kind": "archive",
    "digest": {"sha256": "b28ece8b156d8908840a5606ea91371b2654d30db1d9ac695cec6ee1ac315079"},
    "sizeBytes": 6640910,
    "bagUuid": "8fe86792-5fbe-428a-ac31-8b4d99117494"
  },
  "equivalence": {
    "sourcePayloadEntries": 11,
    "preservedByDigest": 10,
    "metsRoundTrip": true,
    "dropped": [{"path": "data/objects/submissionDocumentation/transfer-A2026-019_Ralph_D_Ragan_Memoir-5b09006a-f35d-46bb-ae77-c7167f78965b/METS.xml", "reason": "submission documentation omitted by profile"}],
    "missing": null
  },
  "droppedWrapping": ["bag-info.txt", "bagit.txt", "manifest-sha256.txt", "tagmanifest-sha256.txt"]
}`

const conversionMarkdown = "# AIP conversion report\n\n" +
	"**Conversion option**: Objects and metadata only\n\n" +
	"## Source AIP details\n\n" +
	"- **Name**: `ITEM_2429-43473.zip-8fe86792-5fbe-428a-ac31-8b4d99117494.7z` (archive)\n" +
	"- **Original checksum**: sha256 `b28ece8b156d8908840a5606ea91371b2654d30db1d9ac695cec6ee1ac315079`\n" +
	"- **Size**: 6.64 MB\n" +
	"- **Original bag UUID**: `8fe86792-5fbe-428a-ac31-8b4d99117494`\n\n" +
	"## Conversion event details\n\n" +
	"- **Event type:** ingestion (`43b780d9-2595-8874-ae15-a1b7db4704ea`)\n" +
	"- **Event outcome:** success, at 2026-11-27T19:23:36Z\n\n" +
	"## File comparisons\n\n" +
	"This table counts files included in the AIP's /data directory - logs, metadata, and preservation objects. " +
	"Bag packaging files are not included in the /data directory of the original AIP bag and are addressed separately below.\n\n" +
	"| Orignal | Retained | Dropped | Missing | METS migrated |\n" +
	"| ---: | ---: | ---: | ---: | ---: |\n" +
	"| 11 | 10 | 1 | 0 | true |\n\n" +
	"### Files intentionally dropped during conversion\n\n" +
	"- `data/objects/submissionDocumentation/transfer-A2026-019_Ralph_D_Ragan_Memoir-5b09006a-f35d-46bb-ae77-c7167f78965b/METS.xml`\n" +
	"  - This is the transfer METS, not the AIP METS file\n\n" +
	"### Bag packaging files dropped\n\n" +
	"- `bag-info.txt`\n- `bagit.txt`\n- `manifest-sha256.txt`\n- `tagmanifest-sha256.txt`\n"

func retainConversionReport(t *testing.T, data string, wantError bool) string {
	t.Helper()
	root := t.TempDir()
	reports := filepath.Join(root, "reports")
	if err := os.Mkdir(reports, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(reports, "import-event.json"), []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(reports, "import-report.md"), []byte("old CLI report"), 0o600); err != nil {
		t.Fatal(err)
	}
	bucket := memblob.OpenBucket(nil)
	t.Cleanup(func() { bucket.Close() })
	a := &Activities{Output: bucket}
	p := ImportParams{Workspace: root, Request: aips.ImportRequest{UUID: uuid.New()}}
	var suite temporalsdk_testsuite.WorkflowTestSuite
	env := suite.NewTestActivityEnvironment()
	env.RegisterActivity(a.RetainReports)
	// Retention also runs on failed imports and retries. The selected label and
	// all facts must come from the JSON, not from an unrelated request default.
	for range 2 {
		_, err := env.ExecuteActivity(a.RetainReports, p)
		if (err != nil) != wantError {
			t.Fatalf("RetainReports error = %v, want error %v", err, wantError)
		}
	}
	gotJSON, err := bucket.ReadAll(t.Context(), aips.OutputKey(p.Request.UUID, "import-event.json"))
	if err != nil || string(gotJSON) != data {
		t.Fatalf("JSON evidence changed: %s (%v)", gotJSON, err)
	}
	mdKey := aips.OutputKey(p.Request.UUID, "import-report.md")
	if wantError {
		if exists, err := bucket.Exists(t.Context(), mdKey); err != nil || exists {
			t.Fatalf("unrenderable JSON retained the CLI report: exists %v, error %v", exists, err)
		}
		return ""
	}
	got, err := bucket.ReadAll(t.Context(), mdKey)
	if err != nil {
		t.Fatal(err)
	}
	return string(got)
}

func TestRetainConversionReport(t *testing.T) {
	if got := retainConversionReport(t, conversionEvent, false); got != conversionMarkdown {
		t.Fatalf("unexpected conversion report:\n%s", got)
	}
}

func TestConversionReportHumanReadableSize(t *testing.T) {
	for _, tc := range []struct {
		size int64
		want string
	}{
		{0, "0 bytes"},
		{1, "1 byte"},
		{999, "999 bytes"},
		{1000, "1 KB"},
		{1024, "1.02 KB"},
		{1500, "1.5 KB"},
		{1_000_000, "1 MB"},
		{6640910, "6.64 MB"},
		{1_000_000_000, "1 GB"},
		{1_000_000_000_000, "1 TB"},
		{1_000_000_000_000_000, "1 PB"},
		{1_000_000_000_000_000_000, "1 EB"},
		{1<<63 - 1, "9.22 EB"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			var report importReport
			if err := json.Unmarshal([]byte(conversionEvent), &report); err != nil {
				t.Fatal(err)
			}
			report.Source.SizeBytes = &tc.size
			md, err := report.markdown()
			if err != nil {
				t.Fatal(err)
			}
			for line := range strings.SplitSeq(md, "\n") {
				if strings.HasPrefix(line, "- **Size**:") {
					if want := "- **Size**: " + tc.want; line != want {
						t.Fatalf("size line = %q, want %q", line, want)
					}
					return
				}
			}
			t.Fatal("missing size line")
		})
	}
}

func TestConversionOptionsAndReasons(t *testing.T) {
	for _, option := range []struct{ profile, label string }{
		{"b", "Objects and metadata only"},
		{"c", "Objects, metadata, and checksum files"},
		{"a", "Original AIP plus objects and metadata"},
	} {
		t.Run(option.profile, func(t *testing.T) {
			data := strings.Replace(conversionEvent, `"profile": "b"`, `"profile": "`+option.profile+`"`, 1)
			data = strings.Replace(
				data,
				`"missing": null`,
				`"missing": ["data/lost.txt: source bytes fail the bag's own sha256 manifest"]`,
				1,
			)
			data = strings.Replace(data, `"eventOutcome": "success"`, `"eventOutcome": "warning"`, 1)
			data = strings.Replace(data, `"metsRoundTrip": true`, `"metsRoundTrip": false`, 1)
			data = strings.Replace(
				data,
				`"dropped": [`,
				`"dropped": [{"path":"data/METS.xml.bak", "reason":"original JSON reason"},`,
				1,
			)
			got := retainConversionReport(t, data, false)
			for _, want := range []string{
				"**Conversion option**: " + option.label,
				"- **Event outcome:** warning, at 2026-11-27T19:23:36Z",
				"| 11 | 10 | 2 | 1 | false |",
				"- `data/METS.xml.bak`\n  - original JSON reason",
				"### Missing files\n\n- data/lost.txt: source bytes fail the bag's own sha256 manifest",
			} {
				if !strings.Contains(got, want) {
					t.Fatalf("report missing %q:\n%s", want, got)
				}
			}
			if strings.Count(got, "This is the transfer METS, not the AIP METS file") != 1 {
				t.Fatal("transfer METS explanation applied to another filename")
			}
			note := "Note: when option 3 (Original AIP plus objects and metadata) is used during conversion, these wrapping files persist inside the compressed AIP in v1, but are removed from v2 during the extraction process."
			if strings.Contains(got, note) != (option.profile == "a") {
				t.Fatal("original AIP note does not match profile")
			}
		})
	}
}

func TestUnrenderableConversionReportRetainsOnlyJSON(t *testing.T) {
	for _, scenario := range []string{"invalid JSON", "unknown profile", "missing count", "missing event ID", "missing size", "missing packaging"} {
		t.Run(scenario, func(t *testing.T) {
			var report map[string]any
			if err := json.Unmarshal([]byte(conversionEvent), &report); err != nil {
				t.Fatal(err)
			}
			switch scenario {
			case "unknown profile":
				report["profile"] = "unknown"
			case "missing count":
				delete(report["equivalence"].(map[string]any), "preservedByDigest")
			case "missing event ID":
				delete(report, "eventIdentifier")
			case "missing size":
				delete(report["source"].(map[string]any), "sizeBytes")
			case "missing packaging":
				delete(report, "droppedWrapping")
			}
			data, err := json.Marshal(report)
			if err != nil {
				t.Fatal(err)
			}
			if scenario == "invalid JSON" {
				data = []byte("{")
			}
			retainConversionReport(t, string(data), true)
		})
	}
}
