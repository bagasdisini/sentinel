package internal

import (
	"crypto/ed25519"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"sentinel/utils"
)

func Sign(args []string) {
	fs := flag.NewFlagSet("sign", flag.ExitOnError)
	keyPath := fs.String("key", "", "Ed25519 private key (PEM)")
	out := fs.String("out", "", "signature output path (default: LIST.sig)")
	_ = fs.Parse(args)

	if *keyPath == "" || fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "sign: -key PRIVKEY.pem LIST.sha256")
		fs.Usage()
		os.Exit(2)
	}
	listPath := fs.Arg(0)
	sigOut := *out
	if sigOut == "" {
		sigOut = utils.DefaultSigPath(listPath)
	}

	priv, err := utils.ReadEd25519PrivatePEM(*keyPath)
	if err != nil {
		utils.Fail(err)
	}
	data, err := os.ReadFile(listPath)
	if err != nil {
		utils.Fail(err)
	}
	sig := ed25519.Sign(priv, data)

	if err := os.WriteFile(sigOut, []byte(hex.EncodeToString(sig)), 0600); err != nil {
		utils.Fail(err)
	}
	fmt.Printf("Wrote signature: %s\n", sigOut)
}
