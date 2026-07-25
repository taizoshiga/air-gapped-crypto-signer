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
