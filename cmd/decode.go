package cmd

import (
	"fmt"
	"os"

	"github.com/parshantdeep/pft-memo-decoder/internal/decoder"
	"github.com/parshantdeep/pft-memo-decoder/internal/display"
	"github.com/spf13/cobra"
)

var decodeHex string

var decodeCmd = &cobra.Command{
	Use:   "decode",
	Short: "Decode a hex-encoded MemoData string",
	Long: `Decode a hex-encoded protobuf MemoData field from a Post Fiat transaction.

The hex string is decoded from the protobuf wire format, extracting fields
like CID (IPFS content identifier), target, kind, schema version, and flags.

Example:
  pft-memo-decoder decode --hex 0a3b6261666b726569...`,
	Run: func(cmd *cobra.Command, args []string) {
		if decodeHex == "" {
			fmt.Fprintln(os.Stderr, "Error: --hex flag is required")
			os.Exit(1)
		}

		ptr, err := decoder.DecodeMemoDataHex(decodeHex)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Decode error: %v\n", err)
			os.Exit(1)
		}

		display.PrintJSON(ptr)
	},
}

func init() {
	decodeCmd.Flags().StringVar(&decodeHex, "hex", "", "Hex-encoded MemoData to decode")
	_ = decodeCmd.MarkFlagRequired("hex")
	rootCmd.AddCommand(decodeCmd)
}
