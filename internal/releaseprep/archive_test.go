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
	for _, out := range []*bytes.Buffer{&first, &second} {
		if err := WriteBinaryZIP(out, target, []byte(binary)); err != nil {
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
	if len(archive.File) != 1 {
		t.Fatalf("unexpected entries: %d", len(archive.File))
	}
	file := archive.File[0]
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
