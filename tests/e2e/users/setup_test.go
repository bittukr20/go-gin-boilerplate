package users

import (
	"os"
	"testing"

	"github.com/bittukr20/go-gin-boilerplate/tests/e2e/testutil"
)

func TestMain(m *testing.M) {
	testutil.InitServer()
	code := m.Run()
	testutil.TeardownServer()
	os.Exit(code)
}
