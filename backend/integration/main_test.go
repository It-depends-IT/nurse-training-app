package integration

import (
	"backend/integration/harness"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if _, err := harness.Setup(5 * time.Minute); err != nil {
		fmt.Fprintln(os.Stderr, "integration tests:", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}
