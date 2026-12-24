package winerror_test

import (
	"errors"
	"log"

	"github.com/d-strobel/gowindows/v2/winerror"
)

func ExampleIsTransient() {
	// err is returned by any function of a gowindows client.
	var err error

	var winErr *winerror.WinError
	switch {
	case errors.Is(err, winerror.ErrNotFound):
		log.Print("object doesn't exist")
	case winerror.IsTransient(err):
		log.Print("retry later")
	case errors.As(err, &winErr):
		// Command is meant for debugging, passwords are redacted.
		log.Print(winErr.Category, winErr.ErrorID, winErr.Command)
	}
}
