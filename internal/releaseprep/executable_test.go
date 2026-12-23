package releaseprep

import (
	"bytes"
	"debug/elf"
	"debug/pe"
	"encoding/binary"
	"strings"
	"testing"
)

func TestVerifyExecutableRejectsIncorrectPackageInputs(t *testing.T) {
	for _, tc := range []struct {
		target Target
		want   string
	}{
		{Target{"linux", "amd64"}, "Linux amd64 ELF"},
		{Target{"windows", "amd64"}, "Windows amd64 PE"},
	} {
		for _, binary := range [][]byte{nil, []byte("a text file"), []byte("MZ"), []byte{0x7f, 'E', 'L', 'F'}} {
			if err := VerifyExecutable(tc.target, binary); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("%+v %q: %v", tc.target, binary, err)
			}
		}
	}
}

// Synthetic headers are parsed only, never written as programs or executed.
func elfHeader(osabi byte) []byte {
	raw := make([]byte, binary.Size(elf.Header64{}))
	copy(raw, []byte(elf.ELFMAG))
	raw[4], raw[5], raw[6], raw[7] = byte(elf.ELFCLASS64), byte(elf.ELFDATA2LSB), byte(elf.EV_CURRENT), osabi
	binary.LittleEndian.PutUint16(raw[16:], uint16(elf.ET_EXEC))
	binary.LittleEndian.PutUint16(raw[18:], uint16(elf.EM_X86_64))
	binary.LittleEndian.PutUint32(raw[20:], uint32(elf.EV_CURRENT))
	binary.LittleEndian.PutUint64(raw[24:], 1)
	binary.LittleEndian.PutUint16(raw[52:], uint16(len(raw)))
	return raw
}

func peHeader(t *testing.T, subsystem uint16) []byte {
	t.Helper()
	var raw bytes.Buffer
	dos := make([]byte, 0x80)
	copy(dos, []byte("MZ"))
	binary.LittleEndian.PutUint32(dos[0x3c:], uint32(len(dos)))
	raw.Write(dos)
	raw.WriteString("PE\x00\x00")
	optional := pe.OptionalHeader64{
		Magic: 0x20b, AddressOfEntryPoint: 1, Subsystem: subsystem, NumberOfRvaAndSizes: 16,
	}
	header := pe.FileHeader{Machine: pe.IMAGE_FILE_MACHINE_AMD64,
		Characteristics: pe.IMAGE_FILE_EXECUTABLE_IMAGE, SizeOfOptionalHeader: uint16(binary.Size(optional)),
	}
	if err := binary.Write(&raw, binary.LittleEndian, header); err != nil {
		t.Fatal(err)
	}
	if err := binary.Write(&raw, binary.LittleEndian, optional); err != nil {
		t.Fatal(err)
	}
	return raw.Bytes()
}

func TestVerifyExecutableRejectsForeignELFAndNonConsolePE(t *testing.T) {
	linux := Target{"linux", "amd64"}
	for _, abi := range []elf.OSABI{elf.ELFOSABI_NONE, elf.ELFOSABI_LINUX} {
		if err := VerifyExecutable(linux, elfHeader(byte(abi))); err != nil {
			t.Fatalf("supported synthetic ELF ABI rejected: %v", err)
		}
	}
	if err := VerifyExecutable(linux, elfHeader(byte(elf.ELFOSABI_FREEBSD))); err == nil ||
		!strings.Contains(err.Error(), "OS ABI") {
		t.Fatalf("foreign ELF label accepted: %v", err)
	}
	windows := Target{"windows", "amd64"}
	if err := VerifyExecutable(windows, peHeader(t, pe.IMAGE_SUBSYSTEM_WINDOWS_CUI)); err != nil {
		t.Fatalf("console PE rejected: %v", err)
	}
	for _, kind := range []uint16{pe.IMAGE_SUBSYSTEM_EFI_APPLICATION, pe.IMAGE_SUBSYSTEM_WINDOWS_GUI} {
		if err := VerifyExecutable(windows, peHeader(t, kind)); err == nil ||
			!strings.Contains(err.Error(), "Windows console") {
			t.Fatalf("non-console PE label accepted: %v", err)
		}
	}
}
