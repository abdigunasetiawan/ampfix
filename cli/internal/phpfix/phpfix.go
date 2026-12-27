// Package phpfix enables only MySQLi and PDO MySQL in a standard Windows XAMPP php.ini.
package phpfix

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var (
	keyPattern = regexp.MustCompile("^[a-zA-Z0-9_.-]+$")
	dllName    = regexp.MustCompile("(?i)^(?:php_)?(mysqli|pdo_mysql)(?:\\.dll)?$")
	moduleName = regexp.MustCompile("(?i)^(?:php_)?[a-z0-9_]+(?:\\.dll)?$")
	section    = regexp.MustCompile("^\\[[a-zA-Z0-9_ .-]+\\]$")
)

type install struct {
	dir, conf, store string
	before           []byte
}

// parseSetting handles single-line directives only. Do not try to infer a
// setting from a multi-line value or conditional [PATH] or [HOST] section.
func parseSetting(line string) (string, string, bool) {
	raw, val, ok := strings.Cut(line, "=")
	key := strings.ToLower(strings.TrimSpace(raw))
	if !ok || !keyPattern.MatchString(key) {
		return "", "", false
	}
	val = strings.TrimSpace(val)
	if len(val) > 0 && (val[0] == '"' || val[0] == '\'') {
		quoted, tail, closed := strings.Cut(val[1:], val[:1])
		if !closed || (strings.TrimSpace(tail) != "" && !strings.HasPrefix(strings.TrimSpace(tail), ";")) {
			return "", "", false
		}
		val = quoted
	} else {
		val, _, _ = strings.Cut(val, ";")
		val = strings.TrimSpace(val)
		if strings.ContainsAny(val, "\"'") {
			return "", "", false
		}
	}
	return key, val, true
}

func (p *install) plan() ([]byte, string, error) {
	lines := strings.Split(string(p.before), "\n")
	inPHP, seenPHP, hasDir := false, false, false
	enabled := map[string]bool{}
	commented := map[string]int{}
	lastDir := -1
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, ";") {
			// Standard settings have no padding after ';'. Ignore tutorial examples.
			if inPHP && strings.HasPrefix(strings.ToLower(line), ";extension") {
				key, val, ok := parseSetting(line[1:])
				m := dllName.FindStringSubmatch(val)
				if ok && key == "extension" && m != nil {
					name := strings.ToLower(m[1])
					if _, dup := commented[name]; dup {
						return nil, "", errFormat
					}
					commented[name] = i
				}
			}
			continue
		}
		if section.MatchString(line) {
			inPHP = strings.EqualFold(line, "[PHP]")
			if inPHP && seenPHP {
				return nil, "", errFormat
			}
			seenPHP = seenPHP || inPHP
			continue
		}
		key, val, ok := parseSetting(line)
		if !ok || !seenPHP {
			return nil, "", errFormat
		}
		switch key {
		case "extension_dir":
			if !inPHP || !(strings.EqualFold(filepath.Clean(val), "ext") || strings.EqualFold(filepath.Clean(val), filepath.Join(p.dir, "ext"))) || strings.Contains(val, "..") {
				return nil, "", errDir
			}
			hasDir = true
			lastDir = i
		case "extension":
			if !inPHP || !moduleName.MatchString(val) {
				return nil, "", errFormat
			}
			if m := dllName.FindStringSubmatch(val); m != nil {
				name := strings.ToLower(m[1])
				if enabled[name] {
					return nil, "", errFormat
				}
				enabled[name] = true
			}
		}
	}
	if !seenPHP || !hasDir {
		return nil, "", errDir
	}
	var diff, insert strings.Builder
	nl := "\n"
	if strings.Contains(string(p.before), "\r\n") {
		nl = "\r\n"
	}
	for _, name := range []string{"mysqli", "pdo_mysql"} {
		if enabled[name] {
			continue
		}
		if i, ok := commented[name]; ok {
			raw := lines[i]
			pos := strings.IndexByte(raw, ';')
			lines[i] = raw[:pos] + raw[pos+1:]
			fmt.Fprintf(&diff, "- ;extension=%s\n", name)
		} else {
			insert.WriteString(nl + "extension=" + name)
		}
		fmt.Fprintf(&diff, "+ extension=%s\n", name)
	}
	if diff.Len() == 0 {
		return p.before, "", nil
	}
	if insert.Len() > 0 {
		raw := lines[lastDir]
		lines[lastDir] = strings.TrimSuffix(raw, "\r") + insert.String() + raw[len(strings.TrimSuffix(raw, "\r")):]
	}
	hash := sha256.Sum256(p.before)
	return []byte(strings.Join(lines, "\n")), fmt.Sprintf("php.ini [%x]\n%s", hash[:8], diff.String()), nil
}

func (p *install) dependencies() error {
	for _, name := range []string{"php.exe", "ext/php_mysqli.dll", "ext/php_pdo_mysql.dll"} {
		if err := regular(filepath.Join(p.dir, name)); err != nil {
			return errDLL
		}
	}
	return nil
}

// php -n prevents loading php.ini and scanned INI directories. Pass the candidate
// as inert text on stdin. Never load user-configured extensions or startup scripts.
func (p *install) probe(data []byte) error {
	if err := p.dependencies(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(p.dir, "php.exe"), "-n", "-d", "extension_dir=\""+filepath.Join(p.dir, "ext")+"\"", "-d", "extension=php_mysqli.dll", "-d", "extension=php_pdo_mysql.dll", "-r",
		`if (extension_loaded("mysqli") && extension_loaded("pdo_mysql") && parse_ini_string(stream_get_contents(STDIN), true, INI_SCANNER_RAW) !== false) echo "AMPFIX_OK";`)
	cmd.Dir = p.dir
	sys := os.Getenv("SystemRoot")
	cmd.Env = []string{"SystemRoot=" + sys, "PATH=" + filepath.Join(sys, "System32")}
	cmd.Stdin = bytes.NewReader(data)
	out, err := cmd.CombinedOutput()
	if err != nil || string(out) != "AMPFIX_OK" {
		return errProbe
	}
	return nil
}

// Preview makes no changes and runs no executable. An empty plan means both
// directives are already enabled and their DLLs are present.
func Preview(root string) (string, error) {
	p, err := open(root)
	if err != nil {
		return "", err
	}
	_, diff, err := p.plan()
	if err != nil {
		return "", err
	}
	return diff, p.dependencies()
}

func ApplyPreview(root, diff string) (string, error) {
	p, err := open(root)
	if err != nil {
		return "", err
	}
	data, proposed, err := p.plan()
	if err != nil {
		return "", err
	}
	if diff == "" || diff != proposed {
		return "", errChanged
	}
	return p.commit(data, p.probe)
}
