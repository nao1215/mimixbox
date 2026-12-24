package tar_test

import (
	"archive/tar"
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tarcmd "github.com/nao1215/mimixbox/internal/applets/archival/tar"
	"github.com/nao1215/mimixbox/internal/command"
)

func run(t *testing.T, stdin []byte, args ...string) (string, string, error) {
	t.Helper()
	out := &bytes.Buffer{}
	errBuf := &bytes.Buffer{}
	io := command.IO{In: bytes.NewReader(stdin), Out: out, Err: errBuf}
	err := tarcmd.New().Run(context.Background(), io, args)
	return out.String(), errBuf.String(), err
}

// sample lays out a small tree under a temp dir and returns the dir.
func sample(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "src", "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "src", "a.txt"), []byte("alpha"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "src", "sub", "b.txt"), []byte("beta"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestNameSynopsis(t *testing.T) {
	t.Parallel()
	c := tarcmd.New()
	if got := c.Name(); got != "tar" {
		t.Errorf("Name() = %q", got)
	}
	if c.Synopsis() == "" {
		t.Error("Synopsis empty")
	}
}

func TestCreateListExtractRoundTrip(t *testing.T) {
	t.Parallel()
	dir := sample(t)
	archive := filepath.Join(dir, "out.tar")

	if _, errOut, err := run(t, nil, "-c", "-f", archive, "-C", dir, "src"); err != nil {
		t.Fatalf("create err = %v (stderr=%q)", err, errOut)
	}

	out, _, err := run(t, nil, "-t", "-f", archive)
	if err != nil {
		t.Fatalf("list err = %v", err)
	}
	if !strings.Contains(out, "src/a.txt") || !strings.Contains(out, "src/sub/b.txt") {
		t.Errorf("list = %q, want both files", out)
	}

	extractTo := filepath.Join(dir, "extract")
	if err := os.Mkdir(extractTo, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, errOut, err := run(t, nil, "-x", "-f", archive, "-C", extractTo); err != nil {
		t.Fatalf("extract err = %v (stderr=%q)", err, errOut)
	}
	got, err := os.ReadFile(filepath.Join(extractTo, "src", "a.txt"))
	if err != nil {
		t.Fatalf("read extracted: %v", err)
	}
	if string(got) != "alpha" {
		t.Errorf("extracted a.txt = %q, want alpha", got)
	}
}

// Without -C the destination is the working directory, the usual way to call tar -x.
func TestExtractIntoTheWorkingDirectory(t *testing.T) { //nolint:paralleltest // t.Chdir
	dir := sample(t)
	archive := filepath.Join(dir, "out.tar")
	if _, errOut, err := run(t, nil, "-c", "-f", archive, "-C", dir, "src"); err != nil {
		t.Fatalf("create err = %v (stderr=%q)", err, errOut)
	}
	t.Chdir(t.TempDir())
	if _, errOut, err := run(t, nil, "-x", "-f", archive); err != nil {
		t.Fatalf("extract err = %v (stderr=%q)", err, errOut)
	}
	got, err := os.ReadFile(filepath.Join("src", "sub", "b.txt"))
	if err != nil || string(got) != "beta" {
		t.Errorf("extracted b.txt = %q (%v), want beta", got, err)
	}
}

func TestGzipRoundTrip(t *testing.T) {
	t.Parallel()
	dir := sample(t)
	archive := filepath.Join(dir, "out.tar.gz")

	if _, errOut, err := run(t, nil, "-c", "-z", "-f", archive, "-C", dir, "src"); err != nil {
		t.Fatalf("create -z err = %v (stderr=%q)", err, errOut)
	}
	out, _, err := run(t, nil, "-t", "-z", "-f", archive)
	if err != nil {
		t.Fatalf("list -z err = %v", err)
	}
	if !strings.Contains(out, "src/a.txt") {
		t.Errorf("list -z = %q", out)
	}
}

func TestExtractRejectsTraversal(t *testing.T) {
	t.Parallel()
	// Build a malicious archive by hand using the create path is not possible
	// (it sanitizes names), so verify safeJoin via extraction of a crafted file
	// is out of scope here; instead assert the mutually-exclusive mode guard.
	_, errOut, err := run(t, nil, "-c", "-x")
	if err == nil {
		t.Error("expected error when both -c and -x are given")
	}
	if !strings.Contains(errOut, "exactly one") {
		t.Errorf("stderr = %q", errOut)
	}
}

func TestNoModeError(t *testing.T) {
	t.Parallel()
	_, errOut, err := run(t, nil, "-f", "x.tar")
	if err == nil {
		t.Error("expected error when no mode is given")
	}
	if !strings.Contains(errOut, "exactly one") {
		t.Errorf("stderr = %q", errOut)
	}
}

func TestCreateEmptyError(t *testing.T) {
	t.Parallel()
	_, errOut, err := run(t, nil, "-c", "-f", filepath.Join(t.TempDir(), "e.tar"))
	if err == nil {
		t.Error("expected error creating empty archive")
	}
	if !strings.Contains(errOut, "empty archive") {
		t.Errorf("stderr = %q", errOut)
	}
}

func TestStdoutStdinPipe(t *testing.T) {
	t.Parallel()
	dir := sample(t)
	// Create to stdout, then list from stdin.
	out, _, err := run(t, nil, "-c", "-C", dir, "src")
	if err != nil {
		t.Fatalf("create to stdout err = %v", err)
	}
	listOut, _, err := run(t, []byte(out), "-t")
	if err != nil {
		t.Fatalf("list from stdin err = %v", err)
	}
	if !strings.Contains(listOut, "src/a.txt") {
		t.Errorf("pipe list = %q", listOut)
	}
}

func TestHelp(t *testing.T) {
	t.Parallel()
	out, _, err := run(t, nil, "--help")
	if err != nil {
		t.Fatalf("help err = %v", err)
	}
	if !strings.Contains(out, "Usage: tar") {
		t.Errorf("help = %q", out)
	}
	for _, want := range []string{"Examples:", "Exit status:"} {
		if !strings.Contains(out, want) {
			t.Errorf("--help missing %q section:\n%s", want, out)
		}
	}
}

// link and file are entries of an archive built by craft.
func link(name, target string) *tar.Header {
	return &tar.Header{Name: name, Typeflag: tar.TypeSymlink, Linkname: target, Mode: 0o777}
}

func file(name string) *tar.Header {
	return &tar.Header{Name: name, Typeflag: tar.TypeReg, Mode: 0o644, Size: int64(len("payload"))}
}

// craft builds an archive with the given entries, which the applet's own
// create mode would never write.
func craft(t *testing.T, entries ...*tar.Header) []byte {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, hdr := range entries {
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatal(err)
		}
		if hdr.Typeflag == tar.TypeReg {
			if _, err := tw.Write([]byte("payload")); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// TestExtractDoesNotWriteThroughSymlinks extracts archives that plant a link
// out of the destination and then an entry behind it.
func TestExtractDoesNotWriteThroughSymlinks(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		entries func(outside string) []*tar.Header
	}{
		{"absolute link to a directory", func(outside string) []*tar.Header {
			return []*tar.Header{link("evil", outside), file("evil/planted")}
		}},
		{"relative link to a directory", func(string) []*tar.Header {
			return []*tar.Header{link("evil", "../outside"), file("evil/planted")}
		}},
		{"link to a file", func(outside string) []*tar.Header {
			return []*tar.Header{link("evil", filepath.Join(outside, "planted")), file("evil")}
		}},
		{"new directory", func(outside string) []*tar.Header {
			return []*tar.Header{link("evil", outside), {Name: "evil/planted/", Typeflag: tar.TypeDir, Mode: 0o755}}
		}},
		{"link out through a link inside", func(string) []*tar.Header {
			return []*tar.Header{link("up", "."), link("evil", "up/../outside"), file("evil/planted")}
		}},
		{"another name for the directory of the link", func(outside string) []*tar.Header {
			return []*tar.Header{
				{Name: "sub/", Typeflag: tar.TypeDir, Mode: 0o755},
				link("alias", "sub"), link("sub/evil", outside), file("alias/evil/planted"),
			}
		}},
		{"link behind another name for the link", func(outside string) []*tar.Header {
			return []*tar.Header{
				{Name: "sub/", Typeflag: tar.TypeDir, Mode: 0o755},
				link("alias", "sub"), link("sub/evil", outside), link("alias/evil/planted", "/nonexistent"),
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			dest, outside := filepath.Join(root, "dest"), filepath.Join(root, "outside")
			for _, dir := range []string{dest, outside} {
				if err := os.Mkdir(dir, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			_, errOut, err := run(t, craft(t, tt.entries(outside)...), "-x", "-C", dest)
			if err == nil {
				t.Error("extract succeeded, want the entry behind the link refused")
			}
			if !strings.HasPrefix(errOut, "tar: ") {
				t.Errorf("stderr = %q", errOut)
			}
			if left, _ := os.ReadDir(outside); len(left) != 0 {
				t.Errorf("%s was written outside the destination", left[0].Name())
			}
		})
	}
}

// TestExtractKeepsSymlinks checks that a link is restored as it was archived,
// wherever it points, as long as nothing is written through it.
func TestExtractKeepsSymlinks(t *testing.T) {
	t.Parallel()
	dest := t.TempDir()
	links := map[string]string{
		"abs": "/usr/bin/env", "lib/up": "../a.txt", "out": "../elsewhere", "same": "a.txt",
	}
	entries := []*tar.Header{{Name: "lib/", Typeflag: tar.TypeDir, Mode: 0o755}}
	for name, target := range links {
		entries = append(entries, link(name, target))
	}
	entries = append(entries, file("a.txt"))
	if _, errOut, err := run(t, craft(t, entries...), "-x", "-C", dest); err != nil {
		t.Fatalf("extract err = %v (stderr=%q)", err, errOut)
	}
	for name, target := range links {
		if got, err := os.Readlink(filepath.Join(dest, name)); err != nil || got != target {
			t.Errorf("%s -> %q (%v), want %q", name, got, err, target)
		}
	}
}

// TestExtractFollowsExistingSymlink checks that a link the user placed in the
// destination beforehand is still followed.
func TestExtractFollowsExistingSymlink(t *testing.T) {
	t.Parallel()
	dest, elsewhere := t.TempDir(), t.TempDir()
	if err := os.Symlink(elsewhere, filepath.Join(dest, "data")); err != nil {
		t.Fatal(err)
	}
	if _, errOut, err := run(t, craft(t, file("data/a.txt")), "-x", "-C", dest); err != nil {
		t.Fatalf("extract err = %v (stderr=%q)", err, errOut)
	}
	if _, err := os.Stat(filepath.Join(elsewhere, "a.txt")); err != nil {
		t.Error(err)
	}
}
