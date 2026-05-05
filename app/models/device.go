package models

// Device represents a network device discovered during scanning.
type Device struct {
	IP     string
	MAC    string
	Name   string
	Vendor string
}

