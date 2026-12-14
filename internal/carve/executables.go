package carve

import (
	"debug/elf"
	"debug/pe"
	"encoding/binary"
	"io"
)

func peExtent(r io.ReaderAt, off, size int64) (int64, bool) {
	h := readAt(r, off, 0x40)
	if len(h) < 0x40 {
		return 0, false
	}
	lfanew := int64(binary.LittleEndian.Uint32(h[0x3C:]))
	if lfanew < 0x40 || lfanew > 4096 {
		return 0, false
	}
	if string(readAt(r, off+lfanew, 4)) != "PE\x00\x00" {
		return 0, false
	}
	f, err := pe.NewFile(io.NewSectionReader(r, off, size-off))
	if err != nil {
		return 0, false
	}
	var end int64
	for _, s := range f.Sections {
		if e := int64(s.Offset) + int64(s.Size); e > end {
			end = e
		}
	}
	var dirs []pe.DataDirectory
	switch oh := f.OptionalHeader.(type) {
	case *pe.OptionalHeader32:
		dirs = oh.DataDirectory[:oh.NumberOfRvaAndSizes]
	case *pe.OptionalHeader64:
		dirs = oh.DataDirectory[:oh.NumberOfRvaAndSizes]
	}
	if len(dirs) > 4 && dirs[4].VirtualAddress != 0 {
		if e := int64(dirs[4].VirtualAddress) + int64(dirs[4].Size); e > end && e <= size-off {
			end = e
		}
	}
	if end == 0 || end > size-off {
		return 0, false
	}
	return end, true
}

func elfExtent(r io.ReaderAt, off, size int64) (int64, bool) {
	f, err := elf.NewFile(io.NewSectionReader(r, off, size-off))
	if err != nil {
		return 0, false
	}
	var end int64
	for _, s := range f.Sections {
		if s.Type != elf.SHT_NOBITS {
			if e := int64(s.Offset + s.FileSize); e > end {
				end = e
			}
		}
	}
	for _, p := range f.Progs {
		if e := int64(p.Off + p.Filesz); e > end {
			end = e
		}
	}
	h := readAt(r, off, 64)
	if len(h) >= 64 {
		if h[4] == 2 { // 64-bit
			shoff := int64(f.ByteOrder.Uint64(h[0x28:]))
			e := shoff + int64(f.ByteOrder.Uint16(h[0x3A:]))*int64(f.ByteOrder.Uint16(h[0x3C:]))
			end = max(end, e)
		} else {
			shoff := int64(f.ByteOrder.Uint32(h[0x20:]))
			e := shoff + int64(f.ByteOrder.Uint16(h[0x2E:]))*int64(f.ByteOrder.Uint16(h[0x30:]))
			end = max(end, e)
		}
	}
	if end <= 0 || end > size-off {
		return 0, false
	}
	return end, true
}
