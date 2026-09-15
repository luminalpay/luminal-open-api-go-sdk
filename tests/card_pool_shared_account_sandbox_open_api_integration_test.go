package openapisdk_test

import "testing"

// TestCardPoolSharedAccountSandboxAllAPIs runs the complete shared-card Sandbox flow,
// including shared-card limit webhook shape checks and wallet-transaction webhook
// recording, while selecting the shared account and card through a card pool.
func TestCardPoolSharedAccountSandboxAllAPIs(t *testing.T) {
	runShareCardSandboxFlow(t, true)
}
