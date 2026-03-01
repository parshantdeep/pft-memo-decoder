package cmd

import (
	"fmt"
	"os"

	"github.com/parshantdeep/pft-memo-decoder/internal/display"
	"github.com/parshantdeep/pft-memo-decoder/internal/xrpl"
	"github.com/spf13/cobra"
)

var txHash string

var txCmd = &cobra.Command{
	Use:   "tx",
	Short: "Look up and decode a single transaction by hash",
	Long: `Fetch a specific XRPL transaction by its hash and decode any
Post Fiat memo fields it contains.

Example:
  pft-memo-decoder tx --hash ABC123DEF456...`,
	Run: func(cmd *cobra.Command, args []string) {
		if txHash == "" {
			fmt.Fprintln(os.Stderr, "Error: --hash flag is required")
			os.Exit(1)
		}

		client := xrpl.NewClient(wsURL)
		fmt.Fprintf(os.Stderr, "Connecting to %s...\n", wsURL)

		if err := client.Connect(); err != nil {
			fmt.Fprintf(os.Stderr, "Connection failed: %v\n", err)
			os.Exit(1)
		}
		defer client.Close()

		fmt.Fprintf(os.Stderr, "Fetching transaction %s...\n", txHash)

		resp, err := client.GetTransaction(txHash)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		// Build a Transaction from the response result.
		tx := &xrpl.Transaction{
			Account:         resp.Result.Account,
			Destination:     resp.Result.Destination,
			TransactionType: resp.Result.TransactionType,
			Hash:            resp.Result.Hash,
			Memos:           resp.Result.Memos,
			Fee:             resp.Result.Fee,
			Sequence:        resp.Result.Sequence,
			Date:            resp.Result.Date,
			LedgerIndex:     resp.Result.LedgerIndex,
		}

		if len(tx.Memos) == 0 {
			fmt.Fprintln(os.Stderr, "Transaction has no memos.")
			// Still print the basic transaction info.
			display.PrintJSON(display.DecodeTransaction(tx))
			return
		}

		out := display.DecodeTransaction(tx)
		display.PrintJSON(out)
	},
}

func init() {
	txCmd.Flags().StringVar(&txHash, "hash", "", "Transaction hash to look up")
	_ = txCmd.MarkFlagRequired("hash")
	rootCmd.AddCommand(txCmd)
}
