package airgapped

import "fmt"

// Input describes a previous output that funds a new transaction.
// The Outpoint is the transaction identifier and output index, and Amount
// is expressed in atomic units of the asset.
type Input struct {
