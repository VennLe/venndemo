package net

type Listener0 interface {
	Accept() (Conn0, error)
	Close() error
	Addr() Addr0
}
