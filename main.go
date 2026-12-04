package main

import (
	"github.com/getxeyronoxz/xcli/cmd"
	"github.com/getxeyronoxz/xcli/internal/logging"
)

func main() {
	defer logging.RecoverPanic("main", func() {
		logging.ErrorPersist("Application terminated due to unhandled panic")
	})

	cmd.Execute()
}
