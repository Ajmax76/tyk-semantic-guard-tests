# tyk-semantic-guard-tests

Zero-dependency Go compliance suite for validating deterministic pre-hit guards in semantic caches (built for Tyk AI Studio).

## Covered Attack Vectors
* **ID & Amount Drift:** Stale `charge_id`, monetary values, and polar negation flips.
* **Duplicate JSON Keys:** Catches Go `encoding/json` silent last-key-wins parser differentials.
* **Unicode Tag Smuggling:** Rejects invisible `U+E0000–U+E007F` tag blocks.

## Usage

```bash
go get [github.com/ajmax76/tyk-semantic-guard-tests](https://github.com/ajmax76/tyk-semantic-guard-tests)
```

```go
package myplugin_test

import (
    "testing"
    semanticguard "[github.com/ajmax76/tyk-semantic-guard-tests](https://github.com/ajmax76/tyk-semantic-guard-tests)"
)

func TestSemanticGuardCompliance(t *testing.T) {
    guard := NewMyGuard() // implements semanticguard.CacheGuard
    semanticguard.RunSemanticGuardSuite(t, guard)
}
```
