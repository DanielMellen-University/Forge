package releaseprep

import (
	"archive/zip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/DanielMellen-University/Forge/internal/version"
)

func buildNativeForge(t *testing.T, root string) (Target, string) {
	t.Helper()
	target := Target{OS: runtime.GOOS, Arch: runtime.GOARCH}
	name, err := target.BinaryName()
	if err != nil {
		t.Skipf("native package test only runs on supported release targets: %v", err)
	}
	binary := filepath.Join(t.TempDir(), name)
	build := exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-o", binary, "./cmd/forge")
	build.Dir = root
	build.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOPROXY=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build native candidate: %v\n%s", err, out)
	}
	return target, binary
}

func TestNativeCandidateContainsTheTestedForgeBinary(t *testing.T) {
	root := filepath.Join("..", "..")
	target, binary := buildNativeForge(t, root)
	name, err := target.BinaryName()
	if err != nil {
		t.Fatal(err)
	}
	payload, err := Load(root, binary, target)
	if err != nil {
		t.Fatal(err)
	}
	dist := t.TempDir()
	archive, checksum, err := WriteCandidate(dist, target, payload)
	if err != nil {
		t.Fatal(err)
	}
	bytes, err := os.ReadFile(archive)
	if err != nil {
		t.Fatal(err)
	}
	sum, err := os.ReadFile(checksum)
	wantSum := fmt.Sprintf("%x  %s\n", sha256.Sum256(bytes), filepath.Base(archive))
	if err != nil || string(sum) != wantSum {
		t.Fatalf("checksum = %q, %v; want %q", sum, err, wantSum)
	}
	reader, err := zip.OpenReader(archive)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	unpacked := filepath.Join(t.TempDir(), name)
	found := false
	for _, file := range reader.File {
		if file.Name != name {
			continue
		}
		found = true
		read, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(read)
		closeErr := read.Close()
		if err != nil || closeErr != nil {
			t.Fatalf("read executable from archive: %v, %v", err, closeErr)
		}
		if err := os.WriteFile(unpacked, data, file.Mode().Perm()); err != nil {
			t.Fatal(err)
		}
	}
	if !found {
		t.Fatal("executable missing from candidate archive")
	}
	check := exec.Command(unpacked, "version")
	if output, err := check.CombinedOutput(); err != nil || string(output) != "forge "+version.Current+"\n" {
		t.Fatalf("candidate version = %q, %v", output, err)
	}
}
