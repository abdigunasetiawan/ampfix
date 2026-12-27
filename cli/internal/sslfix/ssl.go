// Package sslfix edits only the standard XAMPP SSL port directives.
// It never generates keys, changes certificates or restarts services.
package sslfix

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"net"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type install struct {
	dir, conf, mainPath, store string
	before, main               []byte
	include, http              int
}

var (
	includeSSL = regexp.MustCompile("(?i)^Include[ \t]+(?:conf/extra/httpd-ssl\\.conf|\"conf/extra/httpd-ssl\\.conf\")$")
	mainListen = regexp.MustCompile("(?i)^Listen[ \t]+([1-9][0-9]{0,4})(?:[ \t]+http)?$")
	sslListen  = regexp.MustCompile("(?i)^Listen[ \t]+([1-9][0-9]{0,4})(?:[ \t]+https)?$")
	hostStart  = regexp.MustCompile("(?i)^<VirtualHost[ \t]+(?:_default_|\\*):([1-9][0-9]{0,4})[ \t]*>$")
	hostName   = regexp.MustCompile("(?i)^ServerName[ \t]+(?:https://)?[a-z0-9._-]+:([1-9][0-9]{0,4})$")
	sslOn      = regexp.MustCompile("(?i)^SSLEngine[ \t]+on$")
)

func (p *install) parseMain() error {
	p.include = -1
	p.http = 0
	for i, raw := range strings.Split(string(p.main), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || line[0] == '#' {
			continue
		}
		fields := strings.Fields(line)
		switch strings.ToLower(fields[0]) {
		case "include", "includeoptional":
			if strings.ContainsAny(line, "*?[]") {
				return errFormat
			}
			if strings.Contains(strings.ToLower(line), "httpd-ssl.conf") {
				if !includeSSL.MatchString(line) || p.include != -1 {
					return errFormat
				}
				p.include = i
			}
		case "listen":
			match := mainListen.FindStringSubmatch(line)
			if match == nil || p.http != 0 {
				return errFormat
			}
			p.http, _ = strconv.Atoi(match[1])
		case "serverroot":
			value := strings.Trim(strings.TrimSpace(line[len("ServerRoot"):]), "\"")
			if !strings.EqualFold(filepath.Clean(value), p.dir) {
				return errFormat
			}
		case "<virtualhost":
			return errFormat
		}
	}
	if p.include < 0 || p.http == 0 || p.http > 65535 {
		return errFormat
	}
	return nil
}

type layout struct {
	port  int
	lines []string
	// Listen, VirtualHost and ServerName in source order
	matches [3]int
}

func parseSSL(data []byte) (layout, error) {
	cfg := layout{lines: strings.Split(string(data), "\n")}
	stage := 0
	engine := false
	for i, raw := range cfg.lines {
		line := strings.TrimSpace(raw)
		if line == "" || line[0] == '#' {
			continue
		}
		var pattern *regexp.Regexp
		switch strings.ToLower(strings.Fields(line)[0]) {
		case "listen":
			if stage != 0 {
				return cfg, errFormat
			}
			pattern = sslListen
		case "<virtualhost":
			if stage != 1 {
				return cfg, errFormat
			}
			pattern = hostStart
		case "servername":
			if stage != 2 {
				return cfg, errFormat
			}
			pattern = hostName
		case "sslengine":
			if engine || stage < 2 || stage > 3 || !sslOn.MatchString(line) {
				return cfg, errFormat
			}
			engine = true
			continue
		case "</virtualhost>":
			if stage != 3 || !engine {
				return cfg, errFormat
			}
			stage++
			continue
		case "include", "includeoptional", "<ifdefine", "<ifmodule", "<if", "<macro", "<else>":
			return cfg, errFormat
		default:
			continue
		}
		match := pattern.FindStringSubmatch(line)
		if match == nil {
			return cfg, errFormat
		}
		n, _ := strconv.Atoi(match[1])
		if n > 65535 || stage > 0 && n != cfg.port {
			return cfg, errFormat
		}
		cfg.port = n
		cfg.matches[stage] = i
		stage++
	}
	if stage != 4 {
		return cfg, errFormat
	}
	return cfg, nil
}

// Only print the three strictly parsed directives, never other configuration.
func (c layout) edit(port int) ([]byte, string) {
	var diff strings.Builder
	lines := append([]string(nil), c.lines...)
	for index, pattern := range []*regexp.Regexp{sslListen, hostStart, hostName} {
		i := c.matches[index]
		line := strings.TrimSpace(lines[i])
		span := pattern.FindStringSubmatchIndex(line)
		offset := strings.Index(lines[i], line)
		lines[i] = lines[i][:offset+span[2]] + strconv.Itoa(port) + lines[i][offset+span[3]:]
		fmt.Fprintf(&diff, "- %s\n+ %s\n", line, strings.TrimSpace(lines[i]))
	}
	return []byte(strings.Join(lines, "\n")), diff.String()
}

func (p *install) plan(port int) ([]byte, string, error) {
	if port < 1024 || port > 65535 {
		return nil, "", errRange
	}
	if err := p.parseMain(); err != nil {
		return nil, "", err
	}
	cfg, err := parseSSL(p.before)
	if err != nil {
		return nil, "", err
	}
	if cfg.port == port {
		return nil, "", errSame
	}
	if port == p.http {
		return nil, "", errPort
	}
	next, diff := cfg.edit(port)
	sig := sha256.New()
	sig.Write(p.main)
	sig.Write([]byte{0})
	sig.Write(p.before)
	return next, fmt.Sprintf("httpd-ssl.conf [%x]\n%s", sig.Sum(nil)[:8], diff), nil
}
func available(port int) error {
	ln, e := net.Listen("tcp", ":"+strconv.Itoa(port))
	if e != nil {
		return errPort
	}
	return ln.Close()
}
func Preview(root string, port int) (string, error) {
	p, e := open(root)
	if e != nil {
		return "", e
	}
	_, diff, e := p.plan(port)
	if e != nil {
		return "", e
	}
	return diff, available(port)
}
func ApplyPreview(root string, port int, diff string) (string, error) {
	p, e := open(root)
	if e != nil {
		return "", e
	}
	next, expected, e := p.plan(port)
	if e != nil {
		return "", e
	}
	if diff == "" || diff != expected {
		return "", errChanged
	}
	if e = available(port); e != nil {
		return "", e
	}
	return p.commit(next, p.validate)
}

// Refuse to replace unrelated edits with an older backup.
func Restore(root, id string) error {
	p, e := open(root)
	if e != nil {
		return e
	}
	target, e := p.load(id)
	if e != nil {
		return e
	}
	if e = p.parseMain(); e != nil {
		return e
	}
	current, e := parseSSL(p.before)
	if e != nil {
		return e
	}
	old, e := parseSSL(target)
	if e != nil {
		return e
	}
	expected, _ := current.edit(old.port)
	if !bytes.Equal(expected, target) || current.port == old.port {
		return errChanged
	}
	if old.port == p.http {
		return errPort
	}
	if e = available(old.port); e != nil {
		return e
	}
	_, e = p.commit(target, p.validate)
	return e
}
