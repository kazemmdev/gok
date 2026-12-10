package main

import (
	"github.com/kazemmdev/gok"

	"example.com/blog/bootstrap"
)

// One binary serves HTTP (no arguments) and runs every command:
// ./app migrate, ./app route:list, ./app list ...
func main() {
	gok.Run(bootstrap.App())
}
