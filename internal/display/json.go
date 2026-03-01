package display

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/parshantdeep/pft-memo-decoder/internal/decoder"
	"github.com/parshantdeep/pft-memo-decoder/internal/xrpl"
)

// TransactionOutput is the structured output for a decoded transaction.
type TransactionOutput struct {
	Hash            string               `json:"hash,omitempty"`
	Account         string               `json:"account,omitempty"`
	Destination     string               `json:"destination,omitempty"`
	TransactionType string               `json:"transaction_type,omitempty"`
	Fee             string               `json:"fee,omitempty"`
	Timestamp       string               `json:"timestamp,omitempty"`
	Memos           []decoder.DecodedMemo `json:"memos,omitempty"`
}

// xrplEpoch is the XRPL epoch offset (seconds since 2000-01-01T00:00:00Z).
const xrplEpoch = 946684800

// FormatTimestamp converts an XRPL date field to a human-readable timestamp.
func FormatTimestamp(xrplDate int64) string {
	if xrplDate == 0 {
		return ""
	}
	t := time.Unix(xrplDate+xrplEpoch, 0).UTC()
	return t.Format(time.RFC3339)
}

// DecodeTransaction takes an XRPL transaction and produces decoded output.
func DecodeTransaction(tx *xrpl.Transaction) *TransactionOutput {
	out := &TransactionOutput{
		Hash:            tx.Hash,
		Account:         tx.Account,
		Destination:     tx.Destination,
		TransactionType: tx.TransactionType,
		Fee:             tx.Fee,
		Timestamp:       FormatTimestamp(tx.Date),
	}

	for _, mw := range tx.Memos {
		m := mw.Memo
		dm := decoder.DecodeMemo(m.MemoType, m.MemoFormat, m.MemoData)
		out.Memos = append(out.Memos, *dm)
	}

	return out
}

// PrintJSON writes pretty-printed JSON to stdout.
func PrintJSON(v interface{}) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "JSON marshal error: %v\n", err)
		return
	}
	fmt.Println(string(b))
}

// PrintCompact writes compact JSON to stdout (one line per event).
func PrintCompact(v interface{}) {
	b, err := json.Marshal(v)
	if err != nil {
		fmt.Fprintf(os.Stderr, "JSON marshal error: %v\n", err)
		return
	}
	fmt.Println(string(b))
}
