package detect

import (
	"bytes"
	"debug/elf"
	"debug/macho"
	"debug/pe"
	"encoding/binary"
	"fmt"
	"os"
	"strings"

	"github.com/xmhrnx/giode/v2/ui/i18n"
)

// refinePE describes Windows executables and spots installer stubs.
func refinePE(p string, h []byte, r *Result) bool {
	f, err := pe.Open(p)
	if err != nil {
		return false
	}
	defer f.Close()
	var chars uint16 = f.Characteristics
	var subsystem uint16
	var clr bool
	var dirs []pe.DataDirectory
	switch oh := f.OptionalHeader.(type) {
	case *pe.OptionalHeader32:
		subsystem = oh.Subsystem
		dirs = oh.DataDirectory[:oh.NumberOfRvaAndSizes]
	case *pe.OptionalHeader64:
		subsystem = oh.Subsystem
		dirs = oh.DataDirectory[:oh.NumberOfRvaAndSizes]
	}
	if len(dirs) > 14 && dirs[14].VirtualAddress != 0 {
		clr = true
	}
	arch := map[uint16]string{
		pe.IMAGE_FILE_MACHINE_I386: "x86", pe.IMAGE_FILE_MACHINE_AMD64: "x64",
		pe.IMAGE_FILE_MACHINE_ARM64: "ARM64", pe.IMAGE_FILE_MACHINE_ARMNT: "ARM",
		pe.IMAGE_FILE_MACHINE_IA64: "Itanium",
	}[f.Machine]
	if arch == "" {
		arch = fmt.Sprintf("0x%04X", f.Machine)
	}
	sub := map[uint16]string{1: "Native (driver)", 2: "GUI", 3: "Console", 10: "EFI application", 11: "EFI boot driver", 12: "EFI runtime driver"}[subsystem]
	r.detail("Architecture", arch)
	r.detail("Subsystem", sub)
	r.detail("Sections", fmt.Sprint(len(f.Sections)))
	if clr {
		r.detail("Runtime", ".NET (CLR)")
	}

	kind, ext := "Windows executable", "exe"
	switch {
	case chars&pe.IMAGE_FILE_DLL != 0:
		kind, ext = "Windows library (DLL)", "dll"
	case subsystem == 1:
		kind, ext = "Windows driver", "sys"
	case subsystem >= 10 && subsystem <= 12:
		kind, ext = "EFI executable", "efi"
	}
	if clr {
		kind = ".NET " + strings.TrimPrefix(kind, "Windows ")
	}
	r.set(kind+" ("+arch+")", ext, "application/vnd.microsoft.portable-executable", CatExecutable, 0.97, SrcStructure)

	// Overlay: data appended after the last section is where installers
	// and self-extracting archives keep their payload.
	var end int64
	for _, s := range f.Sections {
		if e := int64(s.Offset) + int64(s.Size); e > end {
			end = e
		}
	}
	st, _ := os.Stat(p)
	var certOff int64
	if len(dirs) > 4 && dirs[4].VirtualAddress != 0 {
		certOff = int64(dirs[4].VirtualAddress) // file offset for the security directory
	}
	overlay := st.Size() - end
	if certOff > end {
		overlay = certOff - end
	}
	if certOff > 0 {
		r.detail("Signed", "Authenticode signature present")
	}
	if overlay > 0 {
		r.detail("Overlay", i18n.Intl("{size} appended after the image", "size", humanSize(overlay)))
	}
	installer := installerKind(p, end, overlay, h)
	if installer != "" {
		r.Label = installer + " (" + arch + ")"
		r.detail("Installer", installer)
		r.Category = CatExecutable
	}
	return true
}

// installerKind looks for the markers of common installer and SFX
// stubs in the overlay and the image.
func installerKind(p string, end, overlay int64, h []byte) string {
	f, err := os.Open(p)
	if err != nil {
		return ""
	}
	defer f.Close()
	var ov []byte
	if overlay > 0 {
		ov = make([]byte, min(overlay, 1<<16))
		f.ReadAt(ov, end)
	}
	img := make([]byte, min(end, 4<<20))
	f.ReadAt(img, 0)
	switch {
	case bytes.Contains(ov[:min(len(ov), 64)], []byte("NullsoftInst")) || bytes.Contains(ov, []byte("\xEF\xBE\xAD\xDENullsoftInst")):
		return "NSIS installer"
	case bytes.Contains(img, []byte("Inno Setup")) || bytes.Contains(ov[:min(len(ov), 64)], []byte("zlb\x1a")) || bytes.Contains(ov, []byte("Inno Setup Setup Data")):
		return "Inno Setup installer"
	case bytes.HasPrefix(ov, []byte("7z\xBC\xAF\x27\x1C")):
		return "7-Zip self-extracting archive"
	case bytes.HasPrefix(ov, []byte("Rar!")) || bytes.Contains(img, []byte("WinRAR SFX")):
		return "WinRAR self-extracting archive"
	case bytes.HasPrefix(ov, []byte("PK\x03\x04")):
		return "ZIP self-extracting archive"
	case bytes.HasPrefix(ov, []byte("MSCF")):
		return "Cabinet self-extracting archive"
	case bytes.Contains(img, []byte("InstallShield")):
		return "InstallShield installer"
	case bytes.Contains(img, []byte("WiX Toolset")) || bytes.Contains(img, []byte("WixBundle")):
		return "WiX bundle installer"
	case bytes.Contains(ov, []byte("pyi-windows-manifest")) || bytes.Contains(ov, []byte("MEI\x0c\x0b\x0a\x0b\x0e")):
		return "PyInstaller bundle"
	}
	return ""
}

func refineELF(p string, r *Result) {
	f, err := elf.Open(p)
	if err != nil {
		return
	}
	defer f.Close()
	kind := map[elf.Type]string{elf.ET_EXEC: "ELF executable", elf.ET_DYN: "ELF shared object / PIE", elf.ET_REL: "ELF object file", elf.ET_CORE: "ELF core dump"}[f.Type]
	if kind == "" {
		kind = "ELF file"
	}
	ext := map[elf.Type]string{elf.ET_DYN: "so", elf.ET_REL: "o", elf.ET_CORE: "core"}[f.Type]
	if ext == "" {
		ext = "elf"
	}
	arch := strings.TrimPrefix(f.Machine.String(), "EM_")
	r.set(kind+" ("+arch+")", ext, "application/x-executable", CatExecutable, 0.97, SrcStructure)
	r.detail("Architecture", arch)
	r.detail("OS ABI", strings.TrimPrefix(f.OSABI.String(), "ELFOSABI_"))
	r.detail("Sections", fmt.Sprint(len(f.Sections)))
}

func refineMachO(p string, h []byte, r *Result) {
	if bytes.HasPrefix(h, []byte("\xCA\xFE\xBA\xBE")) {
		if ff, err := macho.OpenFat(p); err == nil {
			var archs []string
			for _, a := range ff.Arches {
				archs = append(archs, strings.TrimPrefix(a.Cpu.String(), "Cpu"))
			}
			ff.Close()
			r.set("Mach-O universal binary", "macho", "application/x-mach-binary", CatExecutable, 0.97, SrcStructure)
			r.detail("Architectures", strings.Join(archs, ", "))
			return
		}
		// Java class: major version follows the magic.
		if len(h) > 8 {
			r.set("Java class file", "class", "application/java-vm", CatExecutable, 0.95, SrcStructure)
			r.detail("Class version", fmt.Sprint(binary.BigEndian.Uint16(h[6:])))
		}
		return
	}
	if f, err := macho.Open(p); err == nil {
		r.detail("Architecture", strings.TrimPrefix(f.Cpu.String(), "Cpu"))
		r.detail("Type", f.Type.String())
		f.Close()
	}
}
