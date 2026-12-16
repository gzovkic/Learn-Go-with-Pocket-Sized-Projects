package pocketlog_test

import (
	"ch4/pocketlog"
	"os"
)

type testWriter struct{
	contents string
}

func (tw *testWriter) Write(p []byte) (n int, err error){
	tw.contents = tw.contents + string(p)
	return len(p), nil
}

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