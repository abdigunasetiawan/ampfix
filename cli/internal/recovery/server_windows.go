package recovery

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

var simpleName = regexp.MustCompile("^[a-zA-Z0-9_$][a-zA-Z0-9_$-]{0,63}$")

func databases(output string) ([]string, error) {
	var names []string
	for _, line := range strings.Split(output, "\n") {
		name := strings.TrimSuffix(line, "\r")
		switch strings.ToLower(name) {
		case "", "mysql", "information_schema", "performance_schema", "sys":
			continue
		}
		if !simpleName.MatchString(name) {
			return nil, exportErr
		}
		names = append(names, name)
	}
	if len(names) == 0 {
		return nil, noData
	}
	return names, nil
}
func salvage(mysql, work string, r *Result, tick func(string), password []byte) error {
	data := filepath.Join(work, "data")
	empty := filepath.Join(work, "empty")
	if e := os.Mkdir(empty, 0700); e != nil {
		return e
	}
	pipe := "AmpFix" + randomID()
	job, e := serverJob()
	if e != nil {
		return e
	}
	defer syscall.CloseHandle(job)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	command := func(ctx context.Context, name string, args ...string) *exec.Cmd {
		c := exec.CommandContext(ctx, filepath.Join(mysql, "bin", name+".exe"), args...)
		c.Dir = work
		c.Env = []string{"SystemRoot=" + os.Getenv("SystemRoot"), "TEMP=" + work, "TMP=" + work, "PATH=" + filepath.Join(os.Getenv("SystemRoot"), "System32")}
		return c
	}
	args := []string{"--no-defaults", "--basedir=" + mysql, "--datadir=" + data, "--tmpdir=" + work, "--pid-file=" + filepath.Join(work, "server.pid"), "--log-error=" + filepath.Join(work, "server.log"), "--skip-networking", "--enable-named-pipe", "--socket=" + pipe, "--skip-slave-start", "--event-scheduler=OFF", "--skip-symbolic-links", "--skip-log-bin", "--plugin-dir=" + empty, "--secure-file-priv=" + empty, fmt.Sprintf("--innodb-force-recovery=%d", r.Mode), "--innodb-buffer-pool-size=32M", "--innodb-buffer-pool-load-at-startup=0", "--innodb-buffer-pool-dump-at-shutdown=0", "--local-infile=0"}
	tick("start")
	server := command(ctx, "mysqld", args...)
	if e := server.Start(); e != nil {
		return e
	}
	if e := attach(job, server.Process.Pid); e != nil {
		server.Process.Kill()
		server.Wait()
		return e
	}
	done := make(chan struct{})
	go func() { server.Wait(); close(done) }()
	conn := []string{"--no-defaults", "--protocol=PIPE", "--socket=" + pipe, "--user=root", "--default-character-set=utf8mb4"}
	ready := false
	defer func() {
		select {
		case <-done:
			return
		default:
		}
		if ready {
			stop, stopCancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer stopCancel()
			runClient(command(stop, "mysqladmin", append(conn, "shutdown")...), password)
			select {
			case <-done:
				return
			case <-time.After(2 * time.Second):
			}
		}
		server.Process.Kill()
		<-done
	}()
	query := func(q string) (string, error) {
		read, finish := context.WithTimeout(ctx, 4*time.Second)
		defer finish()
		c := command(read, "mysql", append(conn, "--batch", "--raw", "--skip-column-names", "-e", q)...)
		var out, stderr bytes.Buffer
		c.Stdout = &out
		c.Stderr = &stderr
		e := runClient(c, password)
		defer clear(stderr.Bytes())
		if e != nil && bytes.Contains(stderr.Bytes(), []byte("ERROR 1045")) {
			return "", authErr
		}
		return strings.ReplaceAll(out.String(), "\r\n", "\n"), e
	}
	deadline := time.After(45 * time.Second)
	for !ready {
		select {
		case <-deadline:
			return failed
		case <-done:
			return failed
		case <-time.After(300 * time.Millisecond):
			text, err := query("SELECT @@datadir, @@version, @@skip_networking")
			if err != nil {
				if err == authErr || err == pipeErr || err == formatErr {
					return err
				}
				continue
			}
			fields := strings.Split(strings.TrimSuffix(text, "\n"), "\t")
			if len(fields) != 3 || !strings.EqualFold(filepath.Clean(fields[0]), data) || !strings.Contains(strings.ToLower(fields[1]), "mariadb") || fields[2] != "1" {
				return pathErr
			}
			ready = true
		}
	}
	text, e := query("SHOW DATABASES")
	if e != nil {
		return exportErr
	}
	names, e := databases(text)
	if e != nil {
		return e
	}
	// Refuse partial privilege-filtered results or unrecognized database folders.
	entries, e := os.ReadDir(data)
	if e != nil {
		return e
	}
	for _, f := range entries {
		if !f.IsDir() {
			continue
		}
		switch strings.ToLower(f.Name()) {
		case "mysql", "performance_schema", "sys", "information_schema":
			continue
		}
		found := false
		for _, name := range names {
			if strings.EqualFold(strings.ReplaceAll(f.Name(), "@002d", "-"), name) {
				found = true
				break
			}
		}
		if !found {
			return exportErr
		}
	}
	tick("export")
	partial := filepath.Join(work, "export.partial")
	out, e := os.OpenFile(partial, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	options := append(conn, "--quick", "--hex-blob", "--skip-lock-tables", "--skip-add-drop-table", "--routines", "--events", "--triggers", "--databases")
	dump := command(ctx, "mysqldump", append(options, names...)...)
	digest := sha256.New()
	dump.Stdout = io.MultiWriter(out, digest)
	e = runClient(dump, password)
	if e == nil {
		e = out.Sync()
	}
	if closeErr := out.Close(); e != nil || closeErr != nil {
		return exportErr
	}
	stat, e := os.Stat(partial)
	if e != nil || stat.Size() == 0 {
		return exportErr
	}
	sum, e := checksum(partial)
	if e != nil || sum != fmt.Sprintf("%x", digest.Sum(nil)) {
		return exportErr
	}
	final := filepath.Join(r.Dir, "recovered.sql")
	if !safePath(r.Dir) {
		return pathErr
	}
	sidecar, e := os.OpenFile(final+".sha256", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	_, e = sidecar.WriteString(sum + "  recovered.sql\r\n")
	if closeErr := sidecar.Close(); e != nil || closeErr != nil {
		return exportErr
	}
	// MoveFile refuses to overwrite an existing destination.
	src, e := syscall.UTF16PtrFromString(partial)
	if e != nil {
		return e
	}
	dst, e := syscall.UTF16PtrFromString(final)
	if e != nil {
		return e
	}
	if e = syscall.MoveFile(src, dst); e != nil {
		return e
	}
	r.SQL = final
	r.SHA256 = sum
	r.Databases = names
	return nil
}
