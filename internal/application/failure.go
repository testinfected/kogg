package application

// failure is why a resource of a component failed to apply. It is an error,
// so it can be returned for a retry, and its cause inspected.
type failure struct {
	kind  string
	cause error
}

// Error says which resource failed and why, such as "Deployment: <cause>".
func (f *failure) Error() string {
	return f.kind + ": " + f.cause.Error()
}

// Unwrap returns the cause, such as the refusal of the API server.
func (f *failure) Unwrap() error {
	return f.cause
}
