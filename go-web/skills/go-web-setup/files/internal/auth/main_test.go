package auth

import (
	"os"
	"testing"

	"app/internal/dbtest"
)

func TestMain(m *testing.M) { os.Exit(dbtest.Main(m)) }
