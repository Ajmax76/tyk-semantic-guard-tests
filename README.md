# tyk-semantic-guard-tests

Zero-dependency Go compliance suite for validating deterministic pre-hit guards in semantic caches.

## Covered Attack Vectors
* **ID & Amount Drift:** Stale `charge_id`, monetary values, and polar negation flips.
* **Duplicate JSON Keys:** Catches Go `encoding/json` silent last-key-wins parser differentials.
* **Unicode Tag Smuggling:** Rejects invisible `U+E0000–U+E007F` tag blocks.

## Usage

To use this suite in your Go project:

go get github.com/ajmax76/tyk-semantic-guard-tests

Then, in your test file:

package myplugin_test

import (
    "testing"
    semanticguard "github.com/ajmax76/tyk-semantic-guard-tests"
)

func TestSemanticGuardCompliance(t *testing.T) {
    guard := NewMyGuard() // implements semanticguard.CacheGuard
    semanticguard.RunSemanticGuardSuite(t, guard)
}
