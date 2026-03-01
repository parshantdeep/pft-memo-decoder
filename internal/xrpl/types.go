package xrpl

// WebSocket request/response types for XRPL.

// SubscribeRequest is sent to subscribe to account transactions.
type SubscribeRequest struct {
	ID      int      `json:"id"`
	Command string   `json:"command"`
	Accounts []string `json:"accounts,omitempty"`
}

// UnsubscribeRequest is sent to unsubscribe from account transactions.
type UnsubscribeRequest struct {
	ID      int      `json:"id"`
	Command string   `json:"command"`
	Accounts []string `json:"accounts,omitempty"`
}

// TxRequest requests a single transaction by hash.
type TxRequest struct {
	ID          int    `json:"id"`
	Command     string `json:"command"`
	Transaction string `json:"transaction"`
	Binary      bool   `json:"binary"`
}

// AccountTxRequest requests transactions for an account.
type AccountTxRequest struct {
	ID      int    `json:"id"`
	Command string `json:"command"`
	Account string `json:"account"`
	Limit   int    `json:"limit,omitempty"`
	Forward bool   `json:"forward,omitempty"`
}

// Memo represents a single XRPL memo entry.
type Memo struct {
	MemoType   string `json:"MemoType,omitempty"`
	MemoFormat string `json:"MemoFormat,omitempty"`
	MemoData   string `json:"MemoData,omitempty"`
}

// MemoWrapper wraps a Memo in the XRPL format.
type MemoWrapper struct {
	Memo Memo `json:"Memo"`
}

// Transaction represents an XRPL transaction with memo fields.
type Transaction struct {
	Account         string        `json:"Account"`
	Destination     string        `json:"Destination,omitempty"`
	TransactionType string        `json:"TransactionType"`
	Hash            string        `json:"hash,omitempty"`
	Memos           []MemoWrapper `json:"Memos,omitempty"`
	Fee             string        `json:"Fee,omitempty"`
	Sequence        int           `json:"Sequence,omitempty"`
	Date            int64         `json:"date,omitempty"`
	// Ledger fields.
	LedgerIndex int64 `json:"ledger_index,omitempty"`
}

// TransactionResult wraps a transaction with its metadata.
type TransactionResult struct {
	Transaction Transaction `json:"transaction,omitempty"`
	// For "tx" command responses, the transaction is at the top level.
	// We handle both formats in the client.
}

// WSResponse is a generic WebSocket response from XRPL.
type WSResponse struct {
	ID     int    `json:"id,omitempty"`
	Type   string `json:"type,omitempty"`
	Status string `json:"status,omitempty"`
	Result struct {
		// For "tx" command.
		Account         string        `json:"Account,omitempty"`
		Destination     string        `json:"Destination,omitempty"`
		TransactionType string        `json:"TransactionType,omitempty"`
		Hash            string        `json:"hash,omitempty"`
		Memos           []MemoWrapper `json:"Memos,omitempty"`
		Fee             string        `json:"Fee,omitempty"`
		Sequence        int           `json:"Sequence,omitempty"`
		Date            int64         `json:"date,omitempty"`
		LedgerIndex     int64         `json:"ledger_index,omitempty"`

		// For "account_tx" command.
		Transactions []struct {
			Tx Transaction `json:"tx,omitempty"`
		} `json:"transactions,omitempty"`
	} `json:"result,omitempty"`

	// For subscription messages (type = "transaction").
	Transaction *Transaction `json:"transaction,omitempty"`

	// Error fields.
	Error        string `json:"error,omitempty"`
	ErrorMessage string `json:"error_message,omitempty"`
}
