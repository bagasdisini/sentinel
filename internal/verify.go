package internal

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"sentinel/utils"
	"strings"
)

func Verify(args []string) {
	fs := flag.NewFlagSet("verify", flag.ExitOnError)
	pub := fs.String("pub", "", "verify signature with Ed25519 public key (PEM)")
	sigPath := fs.String("sig", "", "path to detached signature (defaults to LIST with .sig)")
	_ = fs.Parse(args)

	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "verify: provide exactly one LIST .sha256 (or .sha512) file")
		fs.Usage()
		os.Exit(2)
	}
	listPath := fs.Arg(0)

	if *pub != "" {
		var guessSig string
		if *sigPath != "" {
			guessSig = *sigPath
		} else {
			guessSig = utils.DefaultSigPath(listPath)
		}
		if err := utils.VerifySignature(*pub, listPath, guessSig); err != nil {
			fmt.Printf("SIGNATURE: FAILED (%v)\n", err)
			os.Exit(1)
		}
		fmt.Println("SIGNATURE: OK")
	}

	f, err := os.Open(listPath)
	if err != nil {
		utils.Fail(err)
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	okAll := true
	lineNo := 0

	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		hexDigest, filename, algo, err := utils.ParseSumLine(line)
		if err != nil {
			fmt.Fprintf(os.Stderr, "parse error (line %d): %v\n", lineNo, err)
			okAll = false
			continue
		}
		got, err := utils.FileHash(filename, algo)
		if err != nil {
			fmt.Printf("%s: FAILED (%v)\n", filename, err)
			okAll = false
			continue
		}
		if !strings.EqualFold(got, hexDigest) {
			fmt.Printf("%s: FAILED (mismatch)\n", filename)
			okAll = false
		} else {
			fmt.Printf("%s: OK\n", filename)
		}
	}
	if err := sc.Err(); err != nil {
		utils.Fail(err)
	}
	if !okAll {
		os.Exit(1)
	}
}
