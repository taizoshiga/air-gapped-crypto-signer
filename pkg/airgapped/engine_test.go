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
