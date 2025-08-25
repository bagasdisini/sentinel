package internal

import (
	"fmt"
	"os"
	"path/filepath"
)

func Usage() {
	exe := filepath.Base(os.Args[0])
	fmt.Fprintf(os.Stderr, `Usage:
  %s keygen -priv PRIVKEY.pem -pub PUBKEY.pem
  %s sum [-algo sha256|sha512] [-out FILE.sha256] FILE [FILE...]
  %s sign -key PRIVKEY.pem LIST.sha256 [-out LIST.sig]
  %s verify LIST.sha256 [-pub PUBKEY.pem] [-sig LIST.sig]

Examples:
  # 1) Create keys (once)
  %s keygen -priv signer_private.pem -pub signer_public.pem

  # 2) Produce checksums
  %s sum -algo sha256 movie.mkv photos.zip > checksums.sha256

  # 3) Sign the checksum file
  %s sign -key signer_private.pem checksums.sha256

  # 4) Verify hashes (and signature if public key is given)
  %s verify checksums.sha256 -pub signer_public.pem
`, exe, exe, exe, exe, exe, exe, exe, exe)
}
