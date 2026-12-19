// Package diag defines diagnostic severity, context, and records.
package diag

// Severity classifies a diagnostic.
type Severity int

const (
	Info Severity = iota
	Warning
	Error
)

// Context identifies the source location of a diagnostic.
type Context struct {
	ByteOffset int
	Pattern    int
	Row        int
	Channel    int
	Sample     int
	Effect     int
	Param      int
}

// Diagnostic is a stable-coded message with source context.
type Diagnostic struct {
	Code     string
	Severity Severity
	Message  string
	Context  Context
}
