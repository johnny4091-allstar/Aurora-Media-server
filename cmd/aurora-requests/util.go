package main

import "io"

// io2 writes to every writer, carrying on when one fails (a Windows service has no console).
func io2(w ...io.Writer) io.Writer { return each(w) }

type each []io.Writer

func (e each) Write(p []byte) (int, error) {
	for _, w := range e {
		w.Write(p)
	}
	return len(p), nil
}
