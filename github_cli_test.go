package ejson2env_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Shopify/ejson"
)

func TestV2GitHubActionsCLI(t *testing.T) {
	shell := testShell(t)
	dir := t.TempDir()
	pub, priv, _, err := ejson.GenerateKeypairForScheme("v2")
	if err != nil {
		t.Fatal(err)
	}

	value := "test 'value' with $HOME, 25%\t\nEJSON_EOF\n"
	doc, err := json.Marshal(map[string]any{
		"_public_key": pub,
		"environment": map[string]string{"TOKEN": value, "_REGION": "west"},
	})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "secrets.ejson")
	if err := os.WriteFile(path, doc, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := ejson.EncryptFileInPlace(path); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "run", "./cmd/ejson2env", "--key-from-stdin",
		"--gh-mask-sensitive", "--gh-export-to-env", "--trim-underscore", path)
	cmd.Stdin = strings.NewReader(priv + "\n")
	script, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}

	envFile := filepath.Join(dir, "GitHub env")
	cmd = exec.Command(shell, "-ec", "eval \"$SCRIPT\"\nprintf '%s' \"$TOKEN\"")
	cmd.Env = []string{"GITHUB_ENV=" + envFile, "SCRIPT=" + string(script)}
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("shell failed: %v\n%s", err, output)
	}
	want := "::add-mask::test 'value' with $HOME, 25%25\t%0AEJSON_EOF%0A\n" + value
	if string(output) != want {
		t.Errorf("runner output = %q, want %q", output, want)
	}

	content, err := os.ReadFile(envFile)
	if err != nil {
		t.Fatal(err)
	}
	want = "TOKEN<<EJSON_EOF_\n" + value + "\nEJSON_EOF_\nREGION=west\n"
	if string(content) != want {
		t.Errorf("environment file = %q, want %q", content, want)
	}
}
