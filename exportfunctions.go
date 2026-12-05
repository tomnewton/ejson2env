package ejson2env

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"unicode"

	"al.essio.dev/pkg/shellescape"
)

// ExportEnv writes the passed environment values to the passed
// io.Writer as POSIX shell code. When using eval, pass the output as a single,
// double-quoted argument to prevent word splitting and filename expansion.
func ExportEnv(w io.Writer, values map[string]string) {
	export(w, "export ", values)
}

// ExportQuiet writes the passed environment values to the passed
// io.Writer in %s=%s format, with the same shell quoting requirements as ExportEnv.
func ExportQuiet(w io.Writer, values map[string]string) {
	export(w, "", values)
}

func TrimLeadingUnderscoreExportWrapper(exportfunc ExportFunction) ExportFunction {
	return func(w io.Writer, values map[string]string) {
		newValues := make(map[string]string, len(values))

		for key, value := range values {
			newValues[strings.TrimLeft(key, "_")] = value
		}

		exportfunc(w, newValues)
	}
}

// GitHubMaskWrapper emits shell commands that register secret values with
// the runner before the wrapped exporter runs. Underscore keys are public.
func GitHubMaskWrapper(exportfunc ExportFunction) ExportFunction {
	return func(w io.Writer, values map[string]string) {
		for _, key := range sortedKeys(values) {
			if strings.HasPrefix(key, "_") {
				continue
			}
			value := printableValue(values[key])
			if value != "" {
				// GitHub workflow command data uses percent escapes.
				data := strings.NewReplacer("%", "%25", "\n", "%0A").Replace(value)
				if _, err := fmt.Fprintf(w, "printf '%%s\\n' %s\n", shellescape.Quote("::add-mask::"+data)); err != nil {
					fmt.Fprintf(os.Stderr, "ejson2env failed to write mask command: %v\n", err)
					return
				}
			}
		}
		exportfunc(w, values)
	}
}

// GitHubEnvExportWrapper emits shell commands to append values to the runner's
// environment file. Match the names used by --trim-underscore when requested.
func GitHubEnvExportWrapper(exportfunc ExportFunction, trimUnderscore bool) ExportFunction {
	return func(w io.Writer, values map[string]string) {
		for _, key := range sortedKeys(values) {
			name := key
			if trimUnderscore {
				name = strings.TrimLeft(key, "_")
			}
			if !validKey(name) {
				continue
			}
			value := printableValue(values[key])
			record := name + "=" + value
			if strings.Contains(value, "\n") {
				// The runner treats a line equal to the delimiter as the end.
				delimiter := "EJSON_EOF"
				lines := "\n" + value + "\n"
				for strings.Contains(lines, "\n"+delimiter+"\n") {
					delimiter += "_"
				}
				record = name + "<<" + delimiter + "\n" + value + "\n" + delimiter
			}
			if _, err := fmt.Fprintf(w, "printf '%%s\\n' %s >> \"$GITHUB_ENV\"\n", shellescape.Quote(record)); err != nil {
				fmt.Fprintf(os.Stderr, "ejson2env failed to write GITHUB_ENV export: %v\n", err)
				return
			}
		}
		exportfunc(w, values)
	}
}

func sortedKeys(values map[string]string) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func export(w io.Writer, prefix string, values map[string]string) {
	for _, k := range sortedKeys(values) {
		if !validKey(k) {
			fmt.Fprintln(os.Stderr, "ejson2env blocked invalid key")
			continue
		}
		value := filteredValue(values[k])
		if _, err := fmt.Fprintf(w, "%s%s=%s\n", prefix, k, value); err != nil {
			fmt.Fprintf(os.Stderr, "ejson2env failed to write export: %v\n", err)
		}
	}
}

// validKey accepts only POSIX shell names. Keys are validated when the file is
// read, but options such as --trim-underscore rewrite them afterwards, and an
// empty or otherwise invalid name here would change what the shell executes.
func validKey(k string) bool {
	return validIdentifierPattern.MatchString(k)
}

func printableValue(v string) string {
	printable := strings.Map(func(r rune) rune {
		// Tabs and newlines are safe inside the single quotes the exporter emits.
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, v)

	if printable != v {
		fmt.Fprintln(os.Stderr, "ejson2env trimmed control characters from value")
	}

	return printable
}

func filteredValue(v string) string {
	quoted := shellescape.Quote(printableValue(v))
	// shellescape leaves '=' unquoted, but zsh expands a leading '=' in an
	// assignment value to the corresponding command path.
	if strings.HasPrefix(quoted, "=") {
		return "'" + quoted + "'"
	}
	return quoted
}
