package utils

import (
	"crypto/ed25519"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func DefaultSigPath(listPath string) string {
	ext := filepath.Ext(listPath)
	if ext == "" {
		return listPath + ".sig"
	}
	return strings.TrimSuffix(listPath, ext) + ".sig"
}

func VerifySignature(pubPEM, listPath, sigPath string) error {
	pub, err := ReadEd25519PublicPEM(pubPEM)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(listPath)
	if err != nil {
		return err
	}
	sigHex, err := os.ReadFile(sigPath)
	if err != nil {
		return err
	}
	sig := make([]byte, hex.DecodedLen(len(sigHex)))
	n, err := hex.Decode(sig, []byte(strings.TrimSpace(string(sigHex))))
	if err != nil {
		return fmt.Errorf("bad signature encoding: %w", err)
	}
	sig = sig[:n]
	if !ed25519.Verify(pub, data, sig) {
		return errors.New("invalid signature")
	}
	return nil
}
