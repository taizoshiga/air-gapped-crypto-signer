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
