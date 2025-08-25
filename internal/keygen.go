package internal

import (
	"crypto/ed25519"
	"crypto/rand"
	"flag"
	"fmt"
	"os"
	"sentinel/utils"
)

func Keygen(args []string) {
	fs := flag.NewFlagSet("keygen", flag.ExitOnError)
	privOut := fs.String("priv", "", "output private key PEM (required)")
	pubOut := fs.String("pub", "", "output public key PEM (required)")
	_ = fs.Parse(args)

	if *privOut == "" || *pubOut == "" {
		fmt.Fprintln(os.Stderr, "keygen: -priv and -pub are required")
		fs.Usage()
		os.Exit(2)
	}

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		utils.Fail(err)
	}

	if err := utils.WriteEd25519PrivatePEM(*privOut, priv); err != nil {
		utils.Fail(err)
	}
	if err := utils.WriteEd25519PublicPEM(*pubOut, pub); err != nil {
		utils.Fail(err)
	}
	fmt.Printf("Wrote %s and %s\n", *privOut, *pubOut)
}
