// Package version defines application version constants.
package version

const (
	Major  = 0
	Minor  = 1
	Patch  = 0
	String = "0.1.0"
)

// Full returns the complete version banner.
func Full() string { return "mmpzify " + String }
