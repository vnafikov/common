package io

import "errors"

var (
	ErrRotatingFileWriter = errors.New("rotating file writer error")

	ErrStatFile          = errors.New("cannot get stat of file")
	ErrOpenFile          = errors.New("cannot open file")
	ErrCloseFile         = errors.New("cannot close file")
	ErrRenameFile        = errors.New("cannot rename file")
	ErrDeleteFile        = errors.New("cannot delete file")
	ErrFileAlreadyClosed = errors.New("file is already closed")
	ErrOpenDir           = errors.New("cannot open directory")
	ErrCloseDir          = errors.New("cannot close directory")
	ErrReadDir           = errors.New("cannot read directory")
)
