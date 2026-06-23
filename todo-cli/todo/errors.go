package todo

import "errors"

var (
	ErrOpenFile       = errors.New("cannot open file")
	ErrReadFile       = errors.New("cannot read from file")
	ErrTruncateFile   = errors.New("cannot truncate file")
	ErrWriteFile      = errors.New("cannot write to file")
	ErrJSONFormat     = errors.New("wrong JSON format")
	ErrOutOfBounds    = errors.New("ID out of bounds")
	ErrNameEmptyValue = errors.New("name cannot be empty")
	ErrDescEmptyValue = errors.New("desc cannot be empty")
)
