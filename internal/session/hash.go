package session

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"hash"
	"io"
	"os"

	"github.com/xmhrnx/anyfile/internal/settings"
)

func (s *Session) hash(n *Node) {
	if n.Hashes != nil || n.hashing || n.Local == "" {
		return
	}
	if cfg := settings.Get(); !cfg.Checksums || cfg.ChecksumMaxMB > 0 && n.Size > settings.MB(cfg.ChecksumMaxMB) {
		return
	}
	n.hashing = true
	local := n.Local
	s.background(func() func(bool) {
		out, err := hashFile(local)
		return func(current bool) {
			n.hashing = false
			if current && err == nil {
				n.Hashes = out
			}
		}
	})
}

func hashFile(p string) (map[string]string, error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	hs := []hash.Hash{md5.New(), sha1.New(), sha256.New()}
	if _, err := io.Copy(io.MultiWriter(hs[0], hs[1], hs[2]), f); err != nil {
		return nil, err
	}
	return map[string]string{
		"MD5":     hex.EncodeToString(hs[0].Sum(nil)),
		"SHA-1":   hex.EncodeToString(hs[1].Sum(nil)),
		"SHA-256": hex.EncodeToString(hs[2].Sum(nil)),
	}, nil
}

// Hashing reports whether a checksum job is running for this node.
func (n *Node) Hashing() bool { return n.hashing }
