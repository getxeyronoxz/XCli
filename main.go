package main

import (
	"github.com/getxeyronoxz/XCli/cmd"
	"github.com/getxeyronoxz/XCli/internal/logging"
)

func main() {
	defer logging.RecoverPanic("main", func() {
		logging.ErrorPersist("Application terminated due to unhandled panic")
	})

	cmd.Execute()
}
