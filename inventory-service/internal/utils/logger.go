package utils

import "log"

func Infof(format string, v ...interface{})  { log.Printf("INFO: "+format, v...) }
func Errorf(format string, v ...interface{}) { log.Printf("ERROR: "+format, v...) }
