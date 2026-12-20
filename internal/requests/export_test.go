package requests

import "context"

// For the tests: what the timer does.
func ForgetLibrary()            { forgetLibrary() }
func (s *Server) SyncRequests() { s.syncRequests(context.Background()) }
