package ui

type errMsg struct {
	err error
}

var _ error = *new(errMsg)


func (e errMsg) Error() string {
	return e.err.Error()
}