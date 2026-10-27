package airgapped

import "fmt"

// Input describes a previous output that funds a new transaction.
// The Outpoint is the transaction identifier and output index, and Amount
// is expressed in atomic units of the asset.
type Input struct {
	Outpoint string `json:"outpoint"`
	Amount   uint64 `json:"amount"`
	Address  string `json:"address"`
}

// Output describes a destination and the amount sent to it.
type Output struct {
	Address string `json:"address"`
	Amount  uint64 `json:"amount"`
}

// Request is the unsigned transaction payload that is reviewed and signed
// entirely offline. FeeRate is in atomic units per byte.
type Request struct {
	Asset   string   `json:"asset"`
	Chain   string   `json:"chain"`
	Inputs  []Input  `json:"inputs"`
	Outputs []Output `json:"outputs"`
	FeeRate uint64   `json:"fee_rate"`
	Nonce   uint64   `json:"nonce"`
	Memo    string   `json:"memo"`
}

// Review is the human-readable summary presented before signing.
type Review struct {
	Asset      string   `json:"asset"`
	Chain      string   `json:"chain"`
	TotalIn    uint64   `json:"total_in"`
	TotalOut   uint64   `json:"total_out"`
	Fee        uint64   `json:"fee"`
	Change     uint64   `json:"change"`
	Recipients []string `json:"recipients"`
	Warnings   []string `json:"warnings"`
	Digest     string   `json:"digest"`
	Memo       string   `json:"memo"`
}

// Signed is the offline signing result, ready for transport by QR or file.
type Signed struct {
	Digest    string `json:"digest"`
	Signature string `json:"signature"`
	Payload   string `json:"payload"`
	Asset     string `json:"asset"`
}

// Validate checks structural correctness of a request before any review.
func (r Request) Validate() error {
	if r.Asset == "" {
		return fmt.Errorf("asset is required")
	}
	if r.Chain == "" {
		return fmt.Errorf("chain is required")
	}
	if len(r.Inputs) == 0 {
		return fmt.Errorf("at least one input is required")
	}
	if len(r.Outputs) == 0 {
		return fmt.Errorf("at least one output is required")
	}
	for i, in := range r.Inputs {
		if in.Outpoint == "" {
			return fmt.Errorf("input %d is missing an outpoint", i)
		}
		if in.Amount == 0 {
			return fmt.Errorf("input %d has zero amount", i)
		}
	}
	for i, out := range r.Outputs {
		if out.Address == "" {
			return fmt.Errorf("output %d is missing a destination address", i)
		}
		if out.Amount == 0 {
			return fmt.Errorf("output %d has zero amount", i)
		}
	}
	return nil
}
