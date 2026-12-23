package releaseprep

import (
	"archive/zip"
	"bytes"
	"io"
	"testing"
)

func TestWriteBinaryZIPIsRepeatableAndPreservesExecutableMode(t *testing.T) {
	const binary = "synthetic fixture bytes"
	var first, second bytes.Buffer
	target := Target{"linux", "amd64"}
	payload := Payload{Binary: []byte(binary), Readme: []byte("readme"), License: []byte("license"), Changelog: []byte("changes"), Reference: []byte("reference")}
	for _, out := range []*bytes.Buffer{&first, &second} {
		if err := WriteZIP(out, target, payload); err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(first.Bytes(), second.Bytes()) {
		t.Fatal("archive bytes changed between identical writes")
	}
	archive, err := zip.NewReader(bytes.NewReader(first.Bytes()), int64(first.Len()))
	if err != nil {
		t.Fatal(err)
	}
	if len(archive.File) != 5 {
		t.Fatalf("unexpected entries: %d", len(archive.File))
	}
	for i, name := range []string{"CHANGELOG.md", "LICENSE", "README.md", "docs/REFERENCE.md"} {
		entry := archive.File[i]
		if entry.Name != name || entry.Mode().Perm() != 0o644 || !entry.Modified.Equal(archiveEpoch) {
			t.Fatalf("unexpected document metadata: %s, %v, %v", entry.Name, entry.Mode(), entry.Modified)
		}
	}
	file := archive.File[4]
	if file.Name != "forge" || file.Mode().Perm() != 0o755 || !file.Modified.Equal(archiveEpoch) {
		t.Fatalf("archive metadata = %q %v %v", file.Name, file.Mode(), file.Modified)
	}
	rc, err := file.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()
	got, err := io.ReadAll(rc)
	if err != nil || string(got) != binary {
		t.Fatalf("archive data = %q, %v", got, err)
	}
}

func TestWriteZIPRejectsMissingDocsBeforeWriting(t *testing.T) {
	var output bytes.Buffer
	if err := WriteZIP(&output, Target{"windows", "amd64"}, Payload{Binary: []byte("fixture")}); err == nil ||
		output.Len() != 0 {
		t.Fatalf("incomplete package: written=%d error=%v", output.Len(), err)
	}
}
