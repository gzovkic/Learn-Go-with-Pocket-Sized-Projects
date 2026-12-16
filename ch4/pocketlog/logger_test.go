package pocketlog_test

import (
	"ch4/pocketlog"
	"os"
)

func ExampleLogger_Debugf(){
	debugLogger := pocketlog.New(pocketlog.LevelDebug, os.Stdout)
	debugLogger.Debugf("Hello, %s", "world")
	// Output: Hello, world
}

func ExampleLogger_Debug(){
	debugLogger := pocketlog.New(pocketlog.LevelDebug, os.Stdout)
	debugLogger.Debug("Hello, %s", "world")
	// Output: Hello, world
}