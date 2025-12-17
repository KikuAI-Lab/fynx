// fynx CLI tool for managing policy packs.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/fynx-ai/fynx/pkg/compiler"
	"github.com/fynx-ai/fynx/pkg/crypto"
	"github.com/fynx-ai/fynx/internal/packs"
)

var version = "0.1.0"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "version":
		fmt.Printf("fynx version %s\n", version)
	case "keygen":
		cmdKeygen()
	case "pack":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Usage: fynx pack <build|verify|inspect>")
			os.Exit(1)
		}
		switch os.Args[2] {
		case "build":
			cmdPackBuild()
		case "verify":
			cmdPackVerify()
		case "inspect":
			cmdPackInspect()
		default:
			fmt.Fprintf(os.Stderr, "Unknown pack command: %s\n", os.Args[2])
			os.Exit(1)
		}
	case "help", "-h", "--help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`fynx - Deterministic Content Classifier

Usage:
  fynx <command> [options]

Commands:
  version              Show version
  keygen               Generate Ed25519 key pair
  pack build           Compile YAML to .fynxpack
  pack verify          Verify pack signature
  pack inspect         Show pack contents
  help                 Show this help

Pack Build:
  fynx pack build <input.yaml> -o <output> --key <private.key>

Pack Verify:
  fynx pack verify <pack.json> --pubkey <public.key>

Pack Inspect:
  fynx pack inspect <pack.json>

Keygen:
  fynx keygen --out <prefix>
  Creates <prefix>.key (private) and <prefix>.pub (public)`)
}

func cmdKeygen() {
	prefix := "fynx"
	for i := 2; i < len(os.Args); i++ {
		if os.Args[i] == "--out" && i+1 < len(os.Args) {
			prefix = os.Args[i+1]
			i++
		}
	}

	pub, priv, err := crypto.GenerateKeyPair()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error generating keys: %v\n", err)
		os.Exit(1)
	}

	if err := crypto.SavePrivateKey(priv, prefix+".key"); err != nil {
		fmt.Fprintf(os.Stderr, "Error saving private key: %v\n", err)
		os.Exit(1)
	}

	if err := crypto.SavePublicKey(pub, prefix+".pub"); err != nil {
		fmt.Fprintf(os.Stderr, "Error saving public key: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Generated key pair:\n  Private: %s.key\n  Public:  %s.pub\n", prefix, prefix)
}

func cmdPackBuild() {
	var input, output, keyPath string

	args := os.Args[3:]
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Usage: fynx pack build <input.yaml> -o <output> --key <private.key>")
		os.Exit(1)
	}

	input = args[0]
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "-o", "--output":
			if i+1 < len(args) {
				output = args[i+1]
				i++
			}
		case "--key":
			if i+1 < len(args) {
				keyPath = args[i+1]
				i++
			}
		}
	}

	if output == "" {
		output = input[:len(input)-len(".yaml")]
	}

	var privateKey []byte
	if keyPath != "" {
		var err error
		privateKey, err = crypto.LoadPrivateKey(keyPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading private key: %v\n", err)
			os.Exit(1)
		}
	}

	c := compiler.New(privateKey)
	pack, err := c.CompileFile(input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error compiling pack: %v\n", err)
		os.Exit(1)
	}

	if err := c.WritePackFile(pack, output); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing pack: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Built pack:\n")
	fmt.Printf("  ID:      %s\n", pack.Manifest.PackID)
	fmt.Printf("  Version: %s\n", pack.Manifest.Version)
	fmt.Printf("  Rules:   %d\n", pack.Manifest.RuleCount)
	fmt.Printf("  Hash:    %s\n", pack.Manifest.PackHash[:16]+"...")
	fmt.Printf("  Output:  %s.json, %s.sig\n", output, output)
}

func cmdPackVerify() {
	if len(os.Args) < 4 {
		fmt.Fprintln(os.Stderr, "Usage: fynx pack verify <pack.json> --pubkey <public.key>")
		os.Exit(1)
	}

	packPath := os.Args[3]
	var pubKeyPath string

	for i := 4; i < len(os.Args); i++ {
		if os.Args[i] == "--pubkey" && i+1 < len(os.Args) {
			pubKeyPath = os.Args[i+1]
			i++
		}
	}

	if pubKeyPath == "" {
		fmt.Fprintln(os.Stderr, "Error: --pubkey is required")
		os.Exit(1)
	}

	pubKey, err := crypto.LoadPublicKey(pubKeyPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading public key: %v\n", err)
		os.Exit(1)
	}

	loader := packs.NewLoader(pubKey)
	pack, err := loader.Load(packPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Verification FAILED: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Verification OK\n")
	fmt.Printf("  Pack:    %s@%s\n", pack.Manifest.PackID, pack.Manifest.Version)
	fmt.Printf("  Hash:    %s\n", pack.Manifest.PackHash[:16]+"...")
}

func cmdPackInspect() {
	if len(os.Args) < 4 {
		fmt.Fprintln(os.Stderr, "Usage: fynx pack inspect <pack.json>")
		os.Exit(1)
	}

	packPath := os.Args[3]

	loader := packs.NewLoader(nil) // No verification
	pack, err := loader.Load(packPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading pack: %v\n", err)
		os.Exit(1)
	}

	output, _ := json.MarshalIndent(pack, "", "  ")
	fmt.Println(string(output))
}
