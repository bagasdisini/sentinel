package main

import (
	"os"
	"sentinel/internal"
)

func main() {
	if len(os.Args) < 2 {
		internal.Usage()
		return
	}
	switch os.Args[1] {
	case "sum":
		internal.Sum(os.Args[2:])
	case "verify":
		internal.Verify(os.Args[2:])
	case "keygen":
		internal.Keygen(os.Args[2:])
	case "sign":
		internal.Sign(os.Args[2:])
	default:
		internal.Usage()
	}
}
