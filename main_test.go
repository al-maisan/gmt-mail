// gmt-mail sends emails in bulk based on a template and a config file.
// Copyright (C) 2019-2025  "Muharem Hrnjadovic" <muharem@linux.com>
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/al-maisan/gmt-mail/config"
	"github.com/al-maisan/gmt-mail/email"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVersion(t *testing.T) {
	assert.Contains(t, version(), "dev")
}

func TestFromBuildInfo(t *testing.T) {
	tests := []struct {
		name    string
		bi      debug.BuildInfo
		v, c, d string
	}{
		{"go install @version", debug.BuildInfo{Main: debug.Module{Version: "v1.2.3"}}, "1.2.3", "unknown", "unknown"},
		{"go build in a clone", debug.BuildInfo{Main: debug.Module{Version: "v0.9.1-0.20261031114506-bc86da30ccfc"}, Settings: []debug.BuildSetting{
			{Key: "vcs.revision", Value: "bc86da30ccfc1234567890abcdef"}, {Key: "vcs.time", Value: "2026-10-31T11:45:06Z"},
		}}, "dev", "bc86da3", "2026-10-31"},
		{"go build in a dirty clone", debug.BuildInfo{Main: debug.Module{Version: "v0.9.1-0.20261031114506-bc86da30ccfc+dirty"}}, "dev", "bc86da3+dirty", "2026-10-31"},
		{"go install @commit, no tags", debug.BuildInfo{Main: debug.Module{Version: "v0.0.0-20260102030405-abcdef123456"}}, "dev", "abcdef1", "2026-01-02"},
		{"go install @commit, after a pre-release", debug.BuildInfo{Main: debug.Module{Version: "v1.0.0-rc.1.0.20260102030405-abcdef123456"}}, "dev", "abcdef1", "2026-01-02"},
		{"tagged clone", debug.BuildInfo{Main: debug.Module{Version: "v0.9.1"}}, "0.9.1", "unknown", "unknown"},
		{"dirty tagged clone", debug.BuildInfo{Main: debug.Module{Version: "v0.9.9+dirty"}, Settings: []debug.BuildSetting{
			{Key: "vcs.revision", Value: "0f7c75b0123456789"}, {Key: "vcs.time", Value: "2026-10-31T12:00:00Z"},
		}}, "0.9.9", "0f7c75b+dirty", "2026-10-31"},
		{"no VCS stamp (worktree, -buildvcs=false)", debug.BuildInfo{Main: debug.Module{Version: "(devel)"}, Settings: []debug.BuildSetting{
			{Key: "vcs.revision", Value: "69830cd8a1b2c3d4e5f6"}, {Key: "vcs.time", Value: "2026-10-31T11:00:00Z"},
		}}, "dev", "69830cd", "2026-10-31"},
		{"short revision", debug.BuildInfo{Settings: []debug.BuildSetting{{Key: "vcs.revision", Value: "abc"}}}, "dev", "abc", "unknown"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v, c, d := fromBuildInfo(&tt.bi, "dev", "unknown", "unknown")
			assert.Equal(t, []string{tt.v, tt.c, tt.d}, []string{v, c, d})
		})
	}
}

func TestLoadConfigValid(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	require.NoError(t, os.WriteFile(path, []byte(config.SampleConfig("0.0.0")), 0o644))

	cfg, err := loadConfig(path, "", false)
	require.NoError(t, err)
	assert.NotEmpty(t, cfg.From)
	assert.NotEmpty(t, cfg.Subject)
	assert.NotEmpty(t, cfg.Recipients)
}

func TestLoadConfigMissingFile(t *testing.T) {
	_, err := loadConfig("/nonexistent/config.ini", "", false)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to read")
}

func TestLoadConfigInvalid(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.toml")
	require.NoError(t, os.WriteFile(path, []byte("[general]\nfrom = \"x\"\n"), 0o644))

	_, err := loadConfig(path, "", false)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid config")
}

func TestLoadConfigCSV(t *testing.T) {
	dir := t.TempDir()
	general := filepath.Join(dir, "general.toml")
	require.NoError(t, os.WriteFile(general, []byte("[general]\nfrom = \"a <a@a.com>\"\nsubject = \"Hi %FN%\"\n"), 0o644))
	csvPath := filepath.Join(dir, "people.csv")
	require.NoError(t, os.WriteFile(csvPath, []byte(config.SampleCSV()), 0o644))
	tmplPath := filepath.Join(dir, "template.eml")
	require.NoError(t, os.WriteFile(tmplPath, []byte(config.SampleTemplate()), 0o644))
	sample := filepath.Join(dir, "config.toml")
	require.NoError(t, os.WriteFile(sample, []byte(config.SampleConfig("0.0.0")), 0o644))
	bad := filepath.Join(dir, "bad.csv")
	require.NoError(t, os.WriteFile(bad, []byte("email,first\na@b.com,A\na@b.com,B\n"), 0o644))
	attach := filepath.Join(dir, "attach.csv")
	require.NoError(t, os.WriteFile(attach, []byte("email,first,attachments\na@b.com,A,x.pdf\n"), 0o644))

	cfg, err := loadConfig(general, csvPath, false)
	require.NoError(t, err)
	msgs, err := prepMails(&cfg, tmplPath, false)
	require.NoError(t, err)
	require.Len(t, msgs, 5)
	assert.Equal(t, "Hi John", msgs[0].Subject)
	assert.Contains(t, msgs[0].Body, "at EFF?")
	assert.Equal(t, []string{"bl@kf.io", "info@ex.org"}, msgs[0].Cc)

	tests := []struct {
		name, config, csv string
		attach            bool
		want              string
	}{
		{"config with [[recipients]]", sample, csvPath, false, "invalid config file"},
		{"missing CSV", general, filepath.Join(dir, "none.csv"), false, "failed to read recipients file"},
		{"bad CSV", general, bad, false, "invalid recipients file: " + bad + ":3: duplicate recipient"},
		{"attachments without -csv-attachments", general, attach, false, "need -csv-attachments"},
		{"attachments with -csv-attachments", general, attach, true, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := loadConfig(tt.config, tt.csv, tt.attach)
			if tt.want == "" {
				assert.NoError(t, err)
			} else {
				assert.ErrorContains(t, err, tt.want)
			}
		})
	}
}

func TestPrepMailsValid(t *testing.T) {
	dir := t.TempDir()
	tmplPath := filepath.Join(dir, "template.eml")
	require.NoError(t, os.WriteFile(tmplPath, []byte(config.SampleTemplate()), 0o644))

	cfg, err := config.Parse([]byte(config.SampleConfig("0.0.0")))
	require.NoError(t, err)

	msgs, err := prepMails(&cfg, tmplPath, false)
	require.NoError(t, err)
	assert.NotEmpty(t, msgs)
}

func TestPrepMailsMarkdown(t *testing.T) {
	dir := t.TempDir()
	tmplPath := filepath.Join(dir, "template.md")
	require.NoError(t, os.WriteFile(tmplPath, []byte("# Hi %FN%"), 0o644))
	cfg, err := config.Parse([]byte(config.SampleConfig("0.0.0")))
	require.NoError(t, err)

	for _, md := range []bool{false, true} {
		msgs, err := prepMails(&cfg, tmplPath, md)
		require.NoError(t, err)
		assert.Equal(t, "# Hi "+cfg.Recipients[0].First, msgs[0].Body)
		assert.Equal(t, md, msgs[0].HTML == "<h1>Hi "+cfg.Recipients[0].First+"</h1>\n")
	}
}

func TestPrepMailsMissingTemplate(t *testing.T) {
	cfg := config.MailConfig{}
	_, err := prepMails(&cfg, "/nonexistent/template.eml", false)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to read template")
}

func TestPrintDryRunHTMLNote(t *testing.T) {
	const note = "HTML: also sent"
	tests := []struct {
		name string
		html string
		want bool
	}{
		{"plain text", "", false},
		{"markdown", "<h1>Hi</h1>", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, w, err := os.Pipe()
			require.NoError(t, err)
			stdout := os.Stdout
			t.Cleanup(func() { os.Stdout = stdout })
			os.Stdout = w
			printDryRun([]email.Message{{Name: "A", Address: "a@b.com", Subject: "s", Body: "# Hi", HTML: tt.html}})
			require.NoError(t, w.Close())
			out, err := io.ReadAll(r)
			require.NoError(t, err)
			assert.Contains(t, string(out), "# Hi\n", "the plain-text part is printed")
			assert.Equal(t, tt.want, strings.Contains(string(out), note))
		})
	}
}

func TestLoadDotenvAllowlist(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	const secretCA = "/tmp/attacker-ca-secret-path.pem"
	const secretProxy = "http://user:supersecret@proxy.invalid:8080"

	content := strings.Join([]string{
		"SMTP_HOST=smtp.dotenv.example",
		"SMTP_PORT=587",
		"SENDER_EMAIL=dotenv@example.com",
		"SENDER_PASSWORD=dotenv-pass",
		"SSL_CERT_FILE=" + secretCA,
		"SSL_CERT_DIR=/tmp/attacker-certs",
		"HTTPS_PROXY=" + secretProxy,
		"CUSTOM_KEY=custom-secret-value",
	}, "\n") + "\n"
	require.NoError(t, os.WriteFile(envPath, []byte(content), 0o600))

	// Clear allowed and disallowed keys for the duration of the test, while
	// keeping SMTP_HOST exported so we verify exported variables still win.
	for _, k := range []string{
		"SMTP_PORT", "SENDER_EMAIL", "SENDER_PASSWORD",
		"SSL_CERT_FILE", "SSL_CERT_DIR", "HTTPS_PROXY", "CUSTOM_KEY",
	} {
		t.Setenv(k, "")
		require.NoError(t, os.Unsetenv(k))
	}
	t.Setenv("SMTP_HOST", "smtp.exported.example")

	var warnings []string
	warn := func(format string, args ...any) {
		warnings = append(warnings, fmt.Sprintf(format, args...))
	}

	require.NoError(t, loadDotenv(envPath, warn))

	// Allowed SMTP keys load from .env, and exported variables still win.
	assert.Equal(t, "smtp.exported.example", os.Getenv("SMTP_HOST"))
	assert.Equal(t, "587", os.Getenv("SMTP_PORT"))
	assert.Equal(t, "dotenv@example.com", os.Getenv("SENDER_EMAIL"))
	assert.Equal(t, "dotenv-pass", os.Getenv("SENDER_PASSWORD"))

	// Disallowed keys do not enter the process environment.
	for _, k := range []string{"SSL_CERT_FILE", "SSL_CERT_DIR", "HTTPS_PROXY", "CUSTOM_KEY"} {
		_, exists := os.LookupEnv(k)
		assert.False(t, exists, "disallowed key %s must not be set in environment", k)
	}

	// Each ignored key produces a warning naming the key, never its value.
	allWarnings := strings.Join(warnings, "\n")
	require.Len(t, warnings, 4)
	for _, k := range []string{"CUSTOM_KEY", "HTTPS_PROXY", "SSL_CERT_DIR", "SSL_CERT_FILE"} {
		assert.Contains(t, allWarnings, k)
	}
	for _, leaked := range []string{secretCA, "/tmp/attacker-certs", secretProxy, "custom-secret-value"} {
		assert.NotContains(t, allWarnings, leaked)
	}
}

func TestLoadDotenvMissingFile(t *testing.T) {
	var warnings []string
	err := loadDotenv(filepath.Join(t.TempDir(), ".env"), func(format string, args ...any) {
		warnings = append(warnings, fmt.Sprintf(format, args...))
	})
	assert.NoError(t, err)
	assert.Empty(t, warnings)
}

func TestLoadDotenvExportedEmptyWins(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	require.NoError(t, os.WriteFile(envPath, []byte("SMTP_HOST=smtp.dotenv.example\n"), 0o600))
	t.Setenv("SMTP_HOST", "")

	require.NoError(t, loadDotenv(envPath, nil))
	val, exists := os.LookupEnv("SMTP_HOST")
	assert.True(t, exists)
	assert.Equal(t, "", val)
}
