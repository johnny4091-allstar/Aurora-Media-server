package main

import "io"

var isService bool

// multi writes to every writer, carrying on when one fails: a Windows service has no
// console, and io.MultiWriter would stop before the log file.
func multi(w ...io.Writer) io.Writer { return each(w) }

type each []io.Writer

func (e each) Write(p []byte) (int, error) {
	for _, w := range e {
		w.Write(p)
	}
	return len(p), nil
}
