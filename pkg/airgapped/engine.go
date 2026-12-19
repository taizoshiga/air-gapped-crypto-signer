package airgapped

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Engine performs deterministic offline review and signing. It holds no
// network capability and never persists key material.
type Engine struct {
	assetKey []byte
}

// NewEngine builds an engine from a caller supplied signing key. The key is
// copied so later mutation by the caller cannot change behavior.
func NewEngine(key []byte) (*Engine, error) {
	if len(key) < 16 {
		return nil, fmt.Errorf("signing key must be at least 16 bytes")
	}
	copied := make([]byte, len(key))
	copy(copied, key)
	return &Engine{assetKey: copied}, nil
}

// canonicalRequest is the deterministic byte form used for hashing. Map
// ordering is avoided by using fixed struct fields and sorted inputs.
type canonicalRequest struct {
	Asset   string   `json:"asset"`
	Chain   string   `json:"chain"`
	Inputs  []Input  `json:"inputs"`
	Outputs []Output `json:"outputs"`
	FeeRate uint64   `json:"fee_rate"`
	Nonce   uint64   `json:"nonce"`
	Memo    string   `json:"memo"`
}

// Canonicalize returns the stable byte encoding of a request.
func Canonicalize(r Request) ([]byte, error) {
	if err := r.Validate(); err != nil {
		return nil, err
	}
	inputs := make([]Input, len(r.Inputs))
	copy(inputs, r.Inputs)
	sort.Slice(inputs, func(i, j int) bool {
		if inputs[i].Outpoint != inputs[j].Outpoint {
			return inputs[i].Outpoint < inputs[j].Outpoint
		}
		return inputs[i].Amount < inputs[j].Amount
	})
	outputs := make([]Output, len(r.Outputs))
	copy(outputs, r.Outputs)
	sort.Slice(outputs, func(i, j int) bool {
		if outputs[i].Address != outputs[j].Address {
			return outputs[i].Address < outputs[j].Address
		}
		return outputs[i].Amount < outputs[j].Amount
	})
	canon := canonicalRequest{
		Asset:   r.Asset,
		Chain:   r.Chain,
		Inputs:  inputs,
		Outputs: outputs,
		FeeRate: r.FeeRate,
		Nonce:   r.Nonce,
		Memo:    r.Memo,
	}
	return json.Marshal(canon)
}

// Digest returns the hex encoded SHA-256 digest of the canonical request.
func Digest(r Request) (string, error) {
	canon, err := Canonicalize(r)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(canon)
	return hex.EncodeToString(sum[:]), nil
}

// Review builds the human-readable summary shown on the isolated machine.
// It totals inputs and outputs, computes the fee, and flags risky shapes.
func (e *Engine) Review(r Request) (Review, error) {
	if err := r.Validate(); err != nil {
		return Review{}, err
	}
	var totalIn, totalOut uint64
	for _, in := range r.Inputs {
		totalIn += in.Amount
	}
	for _, out := range r.Outputs {
		totalOut += out.Amount
	}
	if totalOut > totalIn {
		return Review{}, fmt.Errorf("outputs (%d) exceed inputs (%d)", totalOut, totalIn)
	}
	fee := totalIn - totalOut
	digest, err := Digest(r)
	if err != nil {
		return Review{}, err
	}
	recipients := make([]string, 0, len(r.Outputs))
	seen := make(map[string]bool, len(r.Outputs))
	for _, out := range r.Outputs {
		recipients = append(recipients, out.Address)
		if seen[out.Address] {
			continue
		}
		seen[out.Address] = true
	}
	warnings := e.warnings(r, totalIn, fee)
	return Review{
		Asset:      r.Asset,
		Chain:      r.Chain,
		TotalIn:    totalIn,
		TotalOut:   totalOut,
		Fee:        fee,
		Change:     fee,
		Recipients: recipients,
		Warnings:   warnings,
		Digest:     digest,
		Memo:       r.Memo,
	}, nil
}

// warnings flags request shapes that deserve a second look on screen.
func (e *Engine) warnings(r Request, totalIn, fee uint64) []string {
	out := make([]string, 0, 4)
	if totalIn > 0 && fee*100 > totalIn*10 {
		out = append(out, "fee exceeds 10 percent of inputs")
	}
	if len(r.Inputs) > 8 {
		out = append(out, "transaction spends more than 8 inputs")
	}
	if len(r.Outputs) > 8 {
		out = append(out, "transaction creates more than 8 outputs")
	}
	if strings.TrimSpace(r.Memo) != "" {
		out = append(out, "transaction carries a memo field")
	}
	sort.Strings(out)
	return out
}

// Sign produces a deterministic signature over the canonical digest. The
// signature is an HMAC-SHA256 over the digest, encoded with base64.
func (e *Engine) Sign(r Request) (Signed, error) {
	if e == nil || len(e.assetKey) == 0 {
		return Signed{}, fmt.Errorf("engine is not initialized")
	}
	digest, err := Digest(r)
	if err != nil {
		return Signed{}, err
	}
	mac := hmac.New(sha256.New, e.assetKey)
	mac.Write([]byte(digest))
	sig := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	payload := fmt.Sprintf("%s|%s|%s", r.Asset, digest, sig)
	return Signed{
		Digest:    digest,
		Signature: sig,
		Payload:   payload,
		Asset:     r.Asset,
	}, nil
}

// Verify recomputes the signature for a signed payload and reports whether it
// matches the digest carried in the payload.
func (e *Engine) Verify(r Request, s Signed) (bool, error) {
	if e == nil || len(e.assetKey) == 0 {
		return false, fmt.Errorf("engine is not initialized")
	}
	digest, err := Digest(r)
	if err != nil {
		return false, err
	}
	if s.Digest != digest {
		return false, nil
	}
	mac := hmac.New(sha256.New, e.assetKey)
	mac.Write([]byte(digest))
	expected := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(s.Signature)), nil
}

// RenderReview formats a review as a fixed-width text screen suitable for a
// terminal or a printed QR companion sheet.
func RenderReview(rv Review) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Asset:      %s\n", rv.Asset)
	fmt.Fprintf(&b, "Chain:      %s\n", rv.Chain)
	fmt.Fprintf(&b, "Total in:   %d\n", rv.TotalIn)
	fmt.Fprintf(&b, "Total out:  %d\n", rv.TotalOut)
	fmt.Fprintf(&b, "Fee:        %d\n", rv.Fee)
	fmt.Fprintf(&b, "Digest:     %s\n", rv.Digest)
	fmt.Fprintf(&b, "Recipients: %d\n", len(rv.Recipients))
	for _, addr := range rv.Recipients {
		fmt.Fprintf(&b, "  - %s\n", addr)
	}
	if rv.Memo != "" {
		fmt.Fprintf(&b, "Memo:       %s\n", rv.Memo)
	}
	if len(rv.Warnings) == 0 {
		b.WriteString("Warnings:   none\n")
		return b.String()
	}
	b.WriteString("Warnings:\n")
	for _, w := range rv.Warnings {
		fmt.Fprintf(&b, "  - %s\n", w)
	}
	return b.String()
}
