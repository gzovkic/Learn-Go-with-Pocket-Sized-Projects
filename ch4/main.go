package main

import (
	"os"
	"time"

	"ch4/pocketlog"
)

func main(){
	lgr := pocketlog.New(pocketlog.LevelInfo, pocketlog.WithOutput(os.Stdout))

	lgr.Infof("A Little copy is better than a little dependecny")
	lgr.Errorf("Erros are values. Documentatio is for %s", "user")
	lgr.Debugf("Make the zero (%d) value useful.", 0)

	lgr.Infof("Hallo, %d %v", 2022, time.Now())
	
}