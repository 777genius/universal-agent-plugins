package main

import (
	"os"
	"testing"
)

// TestMain keeps every journey of this package away from the administrator
// policy of the machine running it: they compose the production app, and a
// real policy file or a GEMINI_CLI_SYSTEM_SETTINGS_PATH in the environment
// would otherwise change their plans. The managed policy journey installs its
// own fixture reader.
func TestMain(m *testing.M) {
	machineManagedPolicy = nil
	os.Exit(m.Run())
}
