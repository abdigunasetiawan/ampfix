// Package repair updates one standard XAMPP Apache HTTP listener.
// It never changes services, database files, SSL or virtual host definitions.
package repair

import (
	"bytes"
	"fmt"
	"net"
	"regexp"
	"strconv"
	"strings"
)

var (
	directive = regexp.MustCompile("(?i)^[ \t]*Listen(?:[ \t]|$)")
	vhost     = regexp.MustCompile("(?i)^[ \t]*<VirtualHost[ \t]")
	listener  = regexp.MustCompile("(?i)^[ \t]*Listen[ \t]+(?:(?:[0-9.]+|\\[[0-9a-f:]+\\]):)?([0-9]+)(?:[ \t]+http)?[ \t]*(?:#.*)?$")
	server    = regexp.MustCompile("(?i)^[ \t]*ServerName[ \t]+(?:http://)?(?:[a-z0-9_.-]+|\\[[0-9a-f:]+\\]):([0-9]+)[ \t]*(?:#.*)?$")
)

func plan(data []byte, port int) ([]byte, string, error) {
	if port < 1024 || port > 65535 {
		return nil, "", errRange
	}
	lines := strings.Split(string(data), "\n")
	old := ""
	var changes []int
	for i, line := range lines {
		line = strings.TrimSuffix(line, "\r")
		if vhost.MatchString(line) {
			return nil, "", errListen
		}
		if !directive.MatchString(line) {
			continue
		}
		value := listener.FindStringSubmatch(line)
		if value == nil || old != "" {
			return nil, "", errListen
		}
		current, err := strconv.Atoi(value[1])
		if err != nil || current < 1 || current > 65535 || current == 443 || strconv.Itoa(current) != value[1] {
			return nil, "", errListen
		}
		old = value[1]
		changes = append(changes, i)
	}
	if old == "" {
		return nil, "", errListen
	}
	if old == strconv.Itoa(port) {
		return nil, "", errSame
	}
	for i, line := range lines {
		value := server.FindStringSubmatch(strings.TrimSuffix(line, "\r"))
		if value != nil && value[1] == old {
			changes = append(changes, i)
		}
	}
	var diff bytes.Buffer
	for _, i := range changes {
		line := strings.TrimSuffix(lines[i], "\r")
		loc := listener.FindStringSubmatchIndex(line)
		if loc == nil {
			loc = server.FindStringSubmatchIndex(line)
		}
		lines[i] = line[:loc[2]] + strconv.Itoa(port) + lines[i][loc[3]:]
		// A local configuration may contain comments with private information.
		fmt.Fprintf(&diff, "- %s\n+ %s\n", visible(line), visible(lines[i]))
	}
	return []byte(strings.Join(lines, "\n")), diff.String(), nil
}

func visible(line string) string {
	s, _, _ := strings.Cut(line, "#")
	return strings.TrimSpace(s)
}

func available(port int) error {
	l, err := net.Listen("tcp", ":"+strconv.Itoa(port))
	if err != nil {
		return fmt.Errorf("%w (%d)", errPort, port)
	}
	return l.Close()
}

// Preview computes the same edits as Apply without writing anything.
func Preview(root string, port int) (string, error) {
	a, err := openApache(root)
	if err != nil {
		return "", err
	}
	_, diff, err := plan(a.data, port)
	if err != nil {
		return "", err
	}
	return diff, available(port)
}

// Apply returns the backup ID, including when a subsequent validation fails.
func Apply(root string, port int) (string, error) {
	return ApplyPreview(root, port, "")
}

// ApplyPreview refuses to apply a different set of edits after confirmation.
func ApplyPreview(root string, port int, approved string) (string, error) {
	a, err := openApache(root)
	if err != nil {
		return "", err
	}
	next, diff, err := plan(a.data, port)
	if err != nil {
		return "", err
	}
	if approved != "" && diff != approved {
		return "", errChanged
	}
	if err := available(port); err != nil {
		return "", err
	}
	return a.replace(next)
}
