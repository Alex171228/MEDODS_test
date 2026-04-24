package tasktemplate

import "errors"

var ErrInvalidInput = errors.New("invalid task template input")
var ErrConflict = errors.New("task template version conflict")
