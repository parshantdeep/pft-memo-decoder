package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	wsURL string
)

var rootCmd = &cobra.Command{
	Use:   "pft-memo-decoder",
	Short: "Decode Post Fiat XRPL memo fields",
	Long: `A CLI tool that decodes Post Fiat XRPL transaction memo fields.

XRPL memos in the Post Fiat network use hex-encoded protobuf pointers
(MemoType "pf.ptr", MemoFormat "v4") that reference IPFS content.
This tool decodes those memos into human-readable JSON.

Supports three modes:
  watch   - Real-time monitoring of transactions for a wallet address
  decode  - Decode a single hex-encoded MemoData string
  tx      - Look up and decode a specific transaction by hash`,
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&wsURL, "ws-url", "wss://ws.testnet.postfiat.org",
		"XRPL WebSocket URL")
}
