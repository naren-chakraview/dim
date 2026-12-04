package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/naren-chakraview/dim/internal/daemon"
	"github.com/naren-chakraview/dim/internal/functions"
	"github.com/naren-chakraview/dim/internal/pgstore"
	"github.com/naren-chakraview/dim/internal/registry"
	"github.com/naren-chakraview/dim/schemas"
	"github.com/spf13/cobra"
)

// The function registry commands. Signing keys never leave the machine that holds them: keygen
// writes the private key to a file with mode 0600 and prints only the public trust entry.

var functionCmd = &cobra.Command{
	Use:   "function",
	Short: "Sign, store and search functions in the function registry",
}

var functionKeygenCmd = &cobra.Command{
	Use:   "keygen --out <private-key-file>",
	Short: "Generate an Ed25519 signing key and print its trust entry",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		out, _ := cmd.Flags().GetString("out")
		if out == "" {
			return fmt.Errorf("--out is required")
		}
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return err
		}
		if err := os.WriteFile(out, []byte(base64.StdEncoding.EncodeToString(priv)+"\n"), 0o600); err != nil {
			return err
		}
		fmt.Println("ed25519:" + base64.StdEncoding.EncodeToString(pub))
		fmt.Fprintf(os.Stderr, "wrote private key to %s (keep it secret); add the line above to %s\n", out, functions.TrustEnv)
		return nil
	},
}

var functionSignCmd = &cobra.Command{
	Use:   "sign --key <private-key-file> --manifest <manifest.json> --module <file> --out <bundle.json>",
	Short: "Sign a function manifest and module into a bundle",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		keyPath, _ := cmd.Flags().GetString("key")
		manifestPath, _ := cmd.Flags().GetString("manifest")
		modulePath, _ := cmd.Flags().GetString("module")
		out, _ := cmd.Flags().GetString("out")
		for name, v := range map[string]string{"--key": keyPath, "--manifest": manifestPath, "--module": modulePath, "--out": out} {
			if v == "" {
				return fmt.Errorf("%s is required", name)
			}
		}
		keyB64, err := os.ReadFile(keyPath)
		if err != nil {
			return err
		}
		raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(keyB64)))
		if err != nil || len(raw) != ed25519.PrivateKeySize {
			return fmt.Errorf("%s does not hold an Ed25519 private key from keygen", keyPath)
		}
		manifest, err := os.ReadFile(manifestPath)
		if err != nil {
			return err
		}
		module, err := os.ReadFile(modulePath)
		if err != nil {
			return err
		}
		bundle, err := functions.Sign(ed25519.PrivateKey(raw), manifest, module, schemas.CanonicalIDs())
		if err != nil {
			return err
		}
		b, _ := json.MarshalIndent(bundle, "", "  ")
		if err := os.WriteFile(out, append(b, '\n'), 0o644); err != nil {
			return err
		}
		fmt.Fprintf(os.Stderr, "signed bundle written to %s (signer %s)\n", out, bundle.SignerKeyID)
		return nil
	},
}

var functionStoreCmd = &cobra.Command{
	Use:          "store --bundle <bundle.json>",
	SilenceUsage: true,
	Short:        "Admit a signed bundle and store it in the instance database",
	Long:         "Needs " + daemon.DatabaseURLEnv + " and " + functions.TrustEnv + ". A bundle that fails admission is refused and stores nothing.",
	Args:         cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		path, _ := cmd.Flags().GetString("bundle")
		if path == "" {
			return fmt.Errorf("--bundle is required")
		}
		dsn := os.Getenv(daemon.DatabaseURLEnv)
		if dsn == "" {
			return fmt.Errorf("%s is required to store a function", daemon.DatabaseURLEnv)
		}
		trust, err := functions.ParseTrust(os.Getenv(functions.TrustEnv))
		if err != nil {
			return err
		}
		bundle, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		ctx := context.Background()
		st, err := pgstore.Open(ctx, dsn)
		if err != nil {
			return err
		}
		defer st.Close()
		a, err := registry.Install(ctx, st, bundle, trust)
		if err != nil {
			return err
		}
		fmt.Printf("%s@%s\n  module   %s\n  manifest %s\n  signer   %s\n",
			a.Manifest.Name, a.Manifest.Version, a.ModuleHash, a.ManifestHash, a.SignerKeyID)
		return nil
	},
}

var functionSearchCmd = &cobra.Command{
	Use:   "search [--input <type>] [--output <type>] [--text <words>] [--scope <scope>]",
	Short: "Search the latest version of each stored function",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		dsn := os.Getenv(daemon.DatabaseURLEnv)
		if dsn == "" {
			return fmt.Errorf("%s is required to search functions", daemon.DatabaseURLEnv)
		}
		in, _ := cmd.Flags().GetString("input")
		outType, _ := cmd.Flags().GetString("output")
		text, _ := cmd.Flags().GetString("text")
		scope, _ := cmd.Flags().GetString("scope")
		ctx := context.Background()
		st, err := pgstore.Open(ctx, dsn)
		if err != nil {
			return err
		}
		defer st.Close()
		rows, err := st.SearchFunctions(ctx, pgstore.SearchFilter{Input: in, Output: outType, Text: text, Scope: scope})
		if err != nil {
			return err
		}
		for _, r := range rows {
			fmt.Printf("%s@%s  %s -> %s  %s  %s\n", r.Name, r.Version, r.Input, r.Output, r.Scope, r.ModuleHash)
		}
		return nil
	},
}

func init() {
	functionKeygenCmd.Flags().String("out", "", "file to write the private key to (mode 0600)")
	functionSignCmd.Flags().String("key", "", "private key file from keygen")
	functionSignCmd.Flags().String("manifest", "", "manifest JSON file")
	functionSignCmd.Flags().String("module", "", "module file")
	functionSignCmd.Flags().String("out", "", "bundle file to write")
	functionStoreCmd.Flags().String("bundle", "", "signed bundle file")
	functionSearchCmd.Flags().String("input", "", "input type, e.g. invoice.v1 (matches invoice.v1[] too)")
	functionSearchCmd.Flags().String("output", "", "output type")
	functionSearchCmd.Flags().String("text", "", "words in the name or description")
	functionSearchCmd.Flags().String("scope", "", "run, tenant, shared or platform")
	functionCmd.AddCommand(functionKeygenCmd, functionSignCmd, functionStoreCmd, functionSearchCmd)
	rootCmd.AddCommand(functionCmd)
}
