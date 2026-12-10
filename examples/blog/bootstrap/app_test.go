package bootstrap_test

import (
	"testing"

	"github.com/kazemmdev/gok/goktest"

	"example.com/blog/bootstrap"
)

// The app boots, every migration runs, and the health check answers.
func TestAppBoots(t *testing.T) {
	app := goktest.New(t, bootstrap.App())
	app.Get("/up").AssertStatus(200)
}
