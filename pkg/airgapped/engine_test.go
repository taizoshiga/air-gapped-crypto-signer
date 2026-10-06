package airgapped

import (
	"strings"
	"testing"
)

func sampleRequest() Request {
	return Request{
		Asset: "BTC",
		Chain: "mainnet",
		Inputs: []Input{
			{Outpoint: "a1:0", Amount: 100000, Address: "in-a"},
			{Outpoint: "b2:1", Amount: 50000, Address: "in-b"},
		},
		Outputs: []Output{
			{Address: "dest-one", Amount: 120000},
			{Address: "dest-two", Amount: 25000},
		},
		FeeRate: 12,
		Nonce:   7,
		Memo:    "cold storage payout",
	}
}

func TestReviewTotalsAndWarnings(t *testing.T) {
	engine, err := NewEngine([]byte("unit-test-signing-key-0001"))
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	rv, err := engine.Review(sampleRequest())
	if err != nil {
		t.Fatalf("Review: %v", err)
	}
	if rv.TotalIn != 150000 {
		t.Errorf("TotalIn = %d, want 150000", rv.TotalIn)
	}
	if rv.TotalOut != 145000 {
		t.Errorf("TotalOut = %d, want 145000", rv.TotalOut)
	}
	if rv.Fee != 5000 {
		t.Errorf("Fee = %d, want 5000", rv.Fee)
	}
	if len(rv.Recipients) != 2 {
		t.Errorf("Recipients = %d, want 2", len(rv.Recipients))
	}
	if len(rv.Warnings) != 1 || !strings.Contains(rv.Warnings[0], "memo") {
		t.Errorf("Warnings = %v, want memo warning", rv.Warnings)
	}
	if len(rv.Digest) != 64 {
		t.Errorf("Digest length = %d, want 64", len(rv.Digest))
	}
}

func TestSignVerifyRoundTrip(t *testing.T) {
	engine, err := NewEngine([]byte("unit-test-signing-key-0002"))
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	req := sampleRequest()
	signed, err := engine.Sign(req)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	ok, err := engine.Verify(req, signed)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if !ok {
		t.Fatal("Verify returned false for a freshly signed request")
	}

	tampered := req
	tampered.Outputs = []Output{{Address: "dest-one", Amount: 130000}}
	ok, err = engine.Verify(tampered, signed)
	if err != nil {
		t.Fatalf("Verify tampered: %v", err)
	}
	if ok {
		t.Fatal("Verify accepted a tampered request")
	}
}

func TestReviewRejectsOverspend(t *testing.T) {
	engine, err := NewEngine([]byte("unit-test-signing-key-0003"))
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	req := sampleRequest()
	req.Outputs = []Output{{Address: "dest-one", Amount: 999999}}
	if _, err := engine.Review(req); err == nil {
		t.Fatal("Review accepted outputs larger than inputs")
	}
}
