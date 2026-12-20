package main

import "io"

func io2(w ...io.Writer) io.Writer { return io.MultiWriter(w...) }
