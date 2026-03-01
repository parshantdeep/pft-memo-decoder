package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/parshantdeep/pft-memo-decoder/internal/display"
	"github.com/parshantdeep/pft-memo-decoder/internal/xrpl"
	"github.com/spf13/cobra"
)

var (
	watchAddress string
	watchCompact bool
)

var watchCmd = &cobra.Command{
	Use:   "watch",
	Short: "Watch real-time transactions for a wallet address",
	Long: `Subscribe to an XRPL account and decode memo fields from incoming
transactions in real time.

The tool connects to the Post Fiat testnet WebSocket, subscribes to the
given address, and prints decoded memos as they arrive.

Example:
  pft-memo-decoder watch --address rKHwwPqA7EKaeaTbRJ6DfbhLUarSXshcfK`,
	Run: func(cmd *cobra.Command, args []string) {
		if watchAddress == "" {
			fmt.Fprintln(os.Stderr, "Error: --address flag is required")
			os.Exit(1)
		}

		client := xrpl.NewClient(wsURL)
		fmt.Fprintf(os.Stderr, "Connecting to %s...\n", wsURL)

		if err := client.Connect(); err != nil {
			fmt.Fprintf(os.Stderr, "Connection failed: %v\n", err)
			os.Exit(1)
		}
		defer client.Close()

		fmt.Fprintf(os.Stderr, "Connected. Subscribing to %s...\n", watchAddress)

		if err := client.Subscribe([]string{watchAddress}); err != nil {
			fmt.Fprintf(os.Stderr, "Subscribe failed: %v\n", err)
			os.Exit(1)
		}

		// Start ping keepalive.
		client.StartPing()

		// Handle graceful shutdown.
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

		msgCh := make(chan json.RawMessage, 100)

		// Read messages in a goroutine.
		go func() {
			if err := client.ReadMessages(msgCh); err != nil {
				fmt.Fprintf(os.Stderr, "Read error: %v\n", err)
			}
		}()

		fmt.Fprintf(os.Stderr, "Watching for transactions... (Ctrl+C to stop)\n\n")

		for {
			select {
			case <-sigCh:
				fmt.Fprintln(os.Stderr, "\nShutting down.")
				return

			case msg := <-msgCh:
				var resp xrpl.WSResponse
				if err := json.Unmarshal(msg, &resp); err != nil {
					continue
				}

				// Handle subscription confirmation.
				if resp.Type == "response" {
					fmt.Fprintf(os.Stderr, "Subscription confirmed (id=%d)\n", resp.ID)
					continue
				}

				// Handle transaction events.
				if resp.Type == "transaction" && resp.Transaction != nil {
					tx := resp.Transaction
					if len(tx.Memos) == 0 {
						continue
					}

					out := display.DecodeTransaction(tx)
					if watchCompact {
						display.PrintCompact(out)
					} else {
						display.PrintJSON(out)
						fmt.Println("---")
					}
				}
			}
		}
	},
}

func init() {
	watchCmd.Flags().StringVar(&watchAddress, "address", "", "XRPL wallet address to watch")
	watchCmd.Flags().BoolVar(&watchCompact, "compact", false, "Output one JSON object per line")
	_ = watchCmd.MarkFlagRequired("address")
	rootCmd.AddCommand(watchCmd)
}
