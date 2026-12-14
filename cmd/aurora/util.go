package main

import "io"

var isService bool

func multi(w ...io.Writer) io.Writer { return io.MultiWriter(w...) }
