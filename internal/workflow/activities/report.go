// SPDX-FileCopyrightText: 2026 Artefactual Systems Limited
// SPDX-License-Identifier: Apache-2.0

package activities

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// Match the conversion option labels in ui/src/profiles.ts. Keys are the
// external CLI profiles recorded in import-event.json, not application enums.
var conversionOptions = map[string]string{
	"b": "Objects and metadata only",
	"c": "Objects, metadata, and checksum files",
	"a": "Original AIP plus objects and metadata",
}

type droppedFile struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

func (r importReport) lossAccounting() ([]droppedFile, []string, error) {
	eq := r.Equivalence
	if eq.SourcePayloadEntries == nil || eq.PreservedByDigest == nil || eq.MetsRoundTrip == nil ||
		len(eq.Missing) == 0 || len(eq.Dropped) == 0 {
		return nil, nil, errors.New("missing equivalence evidence")
	}
	var dropped []droppedFile
	var missing []string
	if err := json.Unmarshal(eq.Dropped, &dropped); err != nil {
		return nil, nil, err
	}
	if err := json.Unmarshal(eq.Missing, &missing); err != nil {
		return nil, nil, err
	}
	return dropped, missing, nil
}

func (r importReport) markdown() (string, error) {
	option, ok := conversionOptions[r.Profile]
	if !ok {
		return "", fmt.Errorf("unknown report profile %q", r.Profile)
	}
	if r.SchemaVersion != "0.1" || r.EventIdentifier.IdentifierValue == "" ||
		r.EventType == "" || r.EventOutcome == "" || r.EventDateTime == "" ||
		r.Source.Name == "" || r.Source.Kind == "" || r.Source.BagUUID == "" || r.Source.Digest["sha256"] == "" ||
		r.Source.SizeBytes == nil || len(r.DroppedWrapping) == 0 {
		return "", errors.New("missing or unsupported conversion report details")
	}
	dropped, missing, err := r.lossAccounting()
	if err != nil {
		return "", err
	}
	var wrapping []string
	if err := json.Unmarshal(r.DroppedWrapping, &wrapping); err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("# AIP conversion report\n\n")
	fmt.Fprintf(&b, "**Conversion option**: %s\n\n", option)
	b.WriteString("## Source AIP details\n\n")
	fmt.Fprintf(&b, "- **Name**: %s (%s)\n", markdownCode(r.Source.Name), markdownText(r.Source.Kind))
	fmt.Fprintf(&b, "- **Original checksum**: sha256 %s\n", markdownCode(r.Source.Digest["sha256"]))
	fmt.Fprintf(&b, "- **Size**: %s\n", humanReadableSize(*r.Source.SizeBytes))
	fmt.Fprintf(&b, "- **Original bag UUID**: %s\n\n", markdownCode(r.Source.BagUUID))
	b.WriteString("## Conversion event details\n\n")
	fmt.Fprintf(
		&b,
		"- **Event type:** %s (%s)\n",
		markdownText(r.EventType),
		markdownCode(r.EventIdentifier.IdentifierValue),
	)
	fmt.Fprintf(&b, "- **Event outcome:** %s, at %s\n\n", markdownText(r.EventOutcome), markdownText(r.EventDateTime))
	b.WriteString("## File comparisons\n\n")
	b.WriteString(
		"This table counts files included in the AIP's /data directory - logs, metadata, and preservation objects. " +
			"Bag packaging files are not included in the /data directory of the original AIP bag and are addressed separately below.\n\n",
	)
	b.WriteString("| Orignal | Retained | Dropped | Missing | METS migrated |\n")
	b.WriteString("| ---: | ---: | ---: | ---: | ---: |\n")
	fmt.Fprintf(&b, "| %d | %d | %d | %d | %t |\n\n",
		*r.Equivalence.SourcePayloadEntries, *r.Equivalence.PreservedByDigest,
		len(dropped), len(missing), *r.Equivalence.MetsRoundTrip)
	b.WriteString("### Files intentionally dropped during conversion\n\n")
	if len(dropped) == 0 {
		b.WriteString("None.\n")
	}
	for _, d := range dropped {
		if d.Path == "" || d.Reason == "" {
			return "", errors.New("invalid loss accounting")
		}
		reason := d.Reason
		if path.Base(d.Path) == "METS.xml" {
			reason = "This is the transfer METS, not the AIP METS file"
		}
		fmt.Fprintf(&b, "- %s\n  - %s\n", markdownCode(d.Path), markdownText(reason))
	}
	b.WriteString("\n### Bag packaging files dropped\n\n")
	if len(wrapping) == 0 {
		b.WriteString("None.\n")
	}
	for _, name := range wrapping {
		fmt.Fprintf(&b, "- %s\n", markdownCode(name))
	}
	if r.Profile == "a" && len(wrapping) > 0 {
		fmt.Fprintf(&b, "\nNote: when option 3 (%s) is used during conversion, "+
			"these wrapping files persist inside the compressed AIP in v1, "+
			"but are removed from v2 during the extraction process.\n", option)
	}
	if len(missing) > 0 {
		b.WriteString("\n### Missing files\n\n")
		for _, reason := range missing {
			fmt.Fprintf(&b, "- %s\n", markdownText(reason))
		}
	}
	return b.String(), nil
}

func humanReadableSize(size int64) string {
	if size == 1 {
		return "1 byte"
	}
	if size < 1000 {
		return fmt.Sprintf("%d bytes", size)
	}
	units := [...]string{"bytes", "KB", "MB", "GB", "TB", "PB", "EB"}
	value, unit := float64(size), 0
	for value >= 1000 && unit < len(units)-1 {
		value /= 1000
		unit++
	}
	amount := strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", value), "0"), ".")
	return amount + " " + units[unit]
}

// Treat JSON strings as literal text rather than Markdown/HTML instructions.
func markdownText(s string) string {
	return strings.NewReplacer(
		"&", "&amp;", "<", "&lt;", ">", "&gt;",
		"\\", "\\\\", "`", "\\`", "*", "\\*", "_", "\\_", "[", "\\[", "]", "\\]",
		"\r", "\\r", "\n", "\\n",
	).Replace(s)
}

func markdownCode(s string) string {
	s = strings.NewReplacer("\r", "\\r", "\n", "\\n").Replace(s)
	fence := "`"
	for strings.Contains(s, fence) {
		fence += "`"
	}
	if strings.Contains(s, "`") || strings.HasPrefix(s, " ") || strings.HasSuffix(s, " ") {
		s = " " + s + " "
	}
	return fence + s + fence
}

// Replace the CLI's Markdown atomically before either normal or diagnostic
// upload. The JSON and OCFL object remain unchanged; retries are deterministic.
func (r importReport) writeMarkdown(workspace string) error {
	md, err := r.markdown()
	if err != nil {
		return err
	}
	reports := filepath.Join(workspace, "reports")
	f, err := os.CreateTemp(reports, ".import-report-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, writeErr := f.WriteString(md)
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(reports, "import-report.md"))
}

func prepareConversionReport(workspace string) error {
	data, err := os.ReadFile(filepath.Join(workspace, "reports", "import-event.json"))
	if err != nil {
		return err
	}
	var report importReport
	if err := json.Unmarshal(data, &report); err != nil {
		return fmt.Errorf("invalid import-event.json: %w", err)
	}
	return report.writeMarkdown(workspace)
}
