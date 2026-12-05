package ejson2env_test

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/Shopify/ejson2env/v2"
)

func TestExport(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		env           map[string]string
		expected      string
		expectedQuiet string
	}{
		"empty": {
			env:      map[string]string{},
			expected: "",
		},
		"single key": {
			env: map[string]string{
				"key": "value",
			},
			expected:      "export key=value\n",
			expectedQuiet: "key=value\n",
		},
		"attempt command injection in key": {
			env: map[string]string{
				"key; touch pwned.txt": "value",
			},
			expected:      "",
			expectedQuiet: "",
		},
		"newline in key": {
			env: map[string]string{
				"touch pwned.txt;\ndummy": "value",
			},
			expected:      "",
			expectedQuiet: "",
		},
		"attempt command injection in value": {
			env: map[string]string{
				"key": "value; touch pwned.txt",
			},
			expected:      "export key='value; touch pwned.txt'\n",
			expectedQuiet: "key='value; touch pwned.txt'\n",
		},
		"attempt command injection via control characters": {
			env: map[string]string{
				"key": "\bvalue; touch pwned.txt",
			},
			expected:      "export key='value; touch pwned.txt'\n",
			expectedQuiet: "key='value; touch pwned.txt'\n",
		},
		"zsh equals expansion in value": {
			env: map[string]string{
				"key": "=true",
			},
			expected:      "export key='=true'\n",
			expectedQuiet: "key='=true'\n",
		},
		"newline in value": {
			env: map[string]string{
				"key": "value\nnewline",
			},
			expected:      "export key='value\nnewline'\n",
			expectedQuiet: "key='value\nnewline'\n",
		},
		"escaped newlines in value": {
			env: map[string]string{
				"key": "value\\nnewline",
			},
			expected:      "export key='value\\nnewline'\n",
			expectedQuiet: "key='value\\nnewline'\n",
		},
	}

	for label, tc := range cases {
		tc := tc
		t.Run(label, func(t *testing.T) {
			t.Parallel()

			t.Run("ExportEnv", func(t *testing.T) {
				var buf bytes.Buffer
				ejson2env.ExportEnv(&buf, tc.env)
				t.Log(buf.String())

				if buf.String() != tc.expected {
					t.Errorf("expected %q, got %q", tc.expected, buf.String())
				}
			})

			t.Run("ExportQuiet", func(t *testing.T) {
				var buf bytes.Buffer
				ejson2env.ExportQuiet(&buf, tc.env)
				t.Log(buf.String())

				if buf.String() != tc.expectedQuiet {
					t.Errorf("expected %q, got %q", tc.expectedQuiet, buf.String())
				}
			})
		})
	}
}

// TestExportEnvMultipleKeys tests exporting multiple environment variables
// with map key order independence
func TestExportEnvMultipleKeys(t *testing.T) {
	fmt.Println("===== RUNNING TestExportEnvMultipleKeys TEST =====")
	t.Parallel()

	env := map[string]string{
		"key1": "value 1",
		"key2": "value ' with some \" quotes and emoji 🐈",
	}

	var buf bytes.Buffer
	ejson2env.ExportEnv(&buf, env)
	output := buf.String()
	t.Log(output)

	// Check for each expected line individually
	if !strings.Contains(output, "export key1='value 1'") {
		t.Errorf("output missing 'export key1='value 1''")
	}
	if !strings.Contains(output, "export key2='value '\"'\"' with some \" quotes and emoji 🐈'") {
		t.Errorf("output missing key2 with proper escaping")
	}
}

// TestGitHubMaskWrapper tests that the GitHub mask wrapper
// outputs mask commands for non-underscore-prefixed keys
func TestGitHubMaskWrapper(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		env         map[string]string
		expected    []string // lines we expect to see
		notExpected []string // lines we should NOT see
	}{
		"masks secret values": {
			env: map[string]string{
				"SECRET_KEY": "my-secret-value",
				"API_TOKEN":  "token123",
			},
			expected: []string{
				"printf '%s\\n' ::add-mask::token123",
				"printf '%s\\n' ::add-mask::my-secret-value",
				"export API_TOKEN=token123",
				"export SECRET_KEY=my-secret-value",
			},
			notExpected: []string{
				">> \"$GITHUB_ENV\"",
			},
		},
		"does not mask underscore-prefixed keys": {
			env: map[string]string{
				"_PUBLIC_KEY": "public-value",
				"SECRET_KEY":  "secret-value",
			},
			expected: []string{
				"printf '%s\\n' ::add-mask::secret-value",
				"export SECRET_KEY=secret-value",
				"export _PUBLIC_KEY=public-value",
			},
			notExpected: []string{
				"printf '%s\\n' ::add-mask::public-value",
				">> \"$GITHUB_ENV\"",
			},
		},
		"handles special characters in values": {
			env: map[string]string{
				"SECRET": "value with spaces",
			},
			expected: []string{
				"printf '%s\\n' '::add-mask::value with spaces'",
				"export SECRET='value with spaces'",
			},
			notExpected: []string{
				">> \"$GITHUB_ENV\"",
			},
		},
		"empty map": {
			env:         map[string]string{},
			expected:    []string{},
			notExpected: []string{},
		},
	}

	for label, tc := range cases {
		tc := tc
		t.Run(label, func(t *testing.T) {
			t.Parallel()

			var buf bytes.Buffer
			wrapped := ejson2env.GitHubMaskWrapper(ejson2env.ExportEnv)
			wrapped(&buf, tc.env)
			output := buf.String()
			t.Log(output)

			// Check for expected lines
			for _, expected := range tc.expected {
				if !strings.Contains(output, expected) {
					t.Errorf("output missing expected line: %q", expected)
				}
			}

			// Check for lines that should NOT be present
			for _, notExpected := range tc.notExpected {
				if strings.Contains(output, notExpected) {
					t.Errorf("output contains unexpected line: %q", notExpected)
				}
			}
		})
	}
}

// TestGitHubEnvExportWrapper tests that the GitHub env export wrapper
// exports variables to $GITHUB_ENV
func TestGitHubEnvExportWrapper(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		env            map[string]string
		trimUnderscore bool
		expected       []string // lines we expect to see
		notExpected    []string // lines we should NOT see
	}{
		"exports all keys to GITHUB_ENV": {
			env: map[string]string{
				"SECRET_KEY": "my-secret-value",
				"API_TOKEN":  "token123",
			},
			trimUnderscore: false,
			expected: []string{
				"printf '%s\\n' API_TOKEN=token123 >> \"$GITHUB_ENV\"",
				"printf '%s\\n' SECRET_KEY=my-secret-value >> \"$GITHUB_ENV\"",
				"export API_TOKEN=token123",
				"export SECRET_KEY=my-secret-value",
			},
			notExpected: []string{
				"::add-mask::",
			},
		},
		"exports underscore-prefixed keys without trimming": {
			env: map[string]string{
				"_PUBLIC_KEY": "public-value",
			},
			trimUnderscore: false,
			expected: []string{
				"printf '%s\\n' _PUBLIC_KEY=public-value >> \"$GITHUB_ENV\"",
				"export _PUBLIC_KEY=public-value",
			},
			notExpected: []string{
				"::add-mask::",
			},
		},
		"trims underscore when flag is set": {
			env: map[string]string{
				"_PUBLIC_KEY": "public-value",
			},
			trimUnderscore: true,
			expected: []string{
				"printf '%s\\n' PUBLIC_KEY=public-value >> \"$GITHUB_ENV\"",
			},
			notExpected: []string{
				"printf '%s\\n' _PUBLIC_KEY=public-value >> \"$GITHUB_ENV\"",
				"::add-mask::",
			},
		},
		"empty map": {
			env:            map[string]string{},
			trimUnderscore: false,
			expected:       []string{},
			notExpected:    []string{},
		},
	}

	for label, tc := range cases {
		tc := tc
		t.Run(label, func(t *testing.T) {
			t.Parallel()

			var buf bytes.Buffer
			wrapped := ejson2env.GitHubEnvExportWrapper(ejson2env.ExportEnv, tc.trimUnderscore)
			wrapped(&buf, tc.env)
			output := buf.String()
			t.Log(output)

			// Check for expected lines
			for _, expected := range tc.expected {
				if !strings.Contains(output, expected) {
					t.Errorf("output missing expected line: %q", expected)
				}
			}

			// Check for lines that should NOT be present
			for _, notExpected := range tc.notExpected {
				if strings.Contains(output, notExpected) {
					t.Errorf("output contains unexpected line: %q", notExpected)
				}
			}
		})
	}
}

// TestCombinedGitHubWrappers tests that both wrappers work correctly
// when chained together, matching the order in main.go
func TestCombinedGitHubWrappers(t *testing.T) {
	t.Parallel()

	env := map[string]string{
		"_PUBLIC_KEY": "public-value",
		"SECRET_KEY":  "secret-value",
	}

	var buf bytes.Buffer
	// Match the order from main.go:
	// 1. Start with base export function
	// 2. Apply trim wrapper (inner)
	// 3. Apply GITHUB_ENV export wrapper
	// 4. Apply mask wrapper (outer)
	exportFunc := ejson2env.ExportEnv
	exportFunc = ejson2env.TrimLeadingUnderscoreExportWrapper(exportFunc)
	exportFunc = ejson2env.GitHubEnvExportWrapper(exportFunc, true)
	exportFunc = ejson2env.GitHubMaskWrapper(exportFunc)

	exportFunc(&buf, env)
	output := buf.String()
	t.Log(output)

	// Should mask the secret but not the public value
	if !strings.Contains(output, "printf '%s\\n' ::add-mask::secret-value") {
		t.Errorf("output missing mask command for secret-value")
	}

	if strings.Contains(output, "printf '%s\\n' ::add-mask::public-value") {
		t.Errorf("output should not mask public-value (underscore-prefixed)")
	}

	// Should export to GITHUB_ENV with trimmed key names
	if !strings.Contains(output, "printf '%s\\n' PUBLIC_KEY=public-value >> \"$GITHUB_ENV\"") {
		t.Errorf("output missing GITHUB_ENV export with trimmed underscore for PUBLIC_KEY")
	}

	if !strings.Contains(output, "printf '%s\\n' SECRET_KEY=secret-value >> \"$GITHUB_ENV\"") {
		t.Errorf("output missing GITHUB_ENV export for SECRET_KEY")
	}

	// Both keys should be exported with underscore trimmed
	if !strings.Contains(output, "export PUBLIC_KEY=public-value") {
		t.Errorf("output missing export with trimmed underscore for PUBLIC_KEY")
	}

	if !strings.Contains(output, "export SECRET_KEY=secret-value") {
		t.Errorf("output missing export for SECRET_KEY")
	}
}
