package internal

import (
	"flag"
	"fmt"
	"io"
	"os"
	"sentinel/utils"
)

func Sum(args []string) {
	fs := flag.NewFlagSet("sum", flag.ExitOnError)
	algo := fs.String("algo", "sha256", "hash algorithm: sha256 or sha512")
	out := fs.String("out", "", "write results to file (optional)")
	_ = fs.Parse(args)

	files := fs.Args()
	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "sum: at least one FILE is required")
		fs.Usage()
		os.Exit(2)
	}

	var w io.Writer = os.Stdout
	var outFile *os.File
	var err error
	if *out != "" {
		outFile, err = os.Create(*out)
		if err != nil {
			utils.Fail(err)
		}
		defer outFile.Close()
		w = outFile
	}

	for _, p := range files {
		d, err := utils.FileHash(p, *algo)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error hashing %s: %v\n", p, err)
			continue
		}
		fmt.Fprintf(w, "%s  %s\n", d, p) // compatible with sha256sum/sha512sum
	}
}
