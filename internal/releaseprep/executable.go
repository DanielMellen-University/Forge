package releaseprep

import (
	"bytes"
	"debug/elf"
	"debug/pe"
	"fmt"
)

// VerifyExecutable checks the binary's format and target. It does not
// execute the binary or assert provenance or its embedded version.
func VerifyExecutable(target Target, binary []byte) error {
	if err := target.validate(); err != nil {
		return err
	}
	candidate := bytes.NewReader(binary)
	if target.OS == "linux" {
		file, err := elf.NewFile(candidate)
		if err != nil || file.Class != elf.ELFCLASS64 || file.Data != elf.ELFDATA2LSB ||
			file.Machine != elf.EM_X86_64 || (file.Type != elf.ET_EXEC && file.Type != elf.ET_DYN) ||
			file.Entry == 0 {
			return fmt.Errorf("release binary is not a Linux amd64 ELF executable")
		}
		return nil
	}
	file, err := pe.NewFile(candidate)
	if err != nil || file.Machine != pe.IMAGE_FILE_MACHINE_AMD64 ||
		file.Characteristics&pe.IMAGE_FILE_EXECUTABLE_IMAGE == 0 ||
		file.Characteristics&pe.IMAGE_FILE_DLL != 0 {
		return fmt.Errorf("release binary is not a Windows amd64 PE executable")
	}
	header, ok := file.OptionalHeader.(*pe.OptionalHeader64)
	if !ok || header.AddressOfEntryPoint == 0 {
		return fmt.Errorf("release binary is not a Windows amd64 PE executable")
	}
	return nil
}
