package logging

import (
	"log"
	"os"
)

var Logger = log.New(os.Stdout, "[gocacheproxy]", log.LstdFlags)
