package entry

import "errors"

var ErrInvalid = errors.New("invalid archiveguard value")

func Validate(e ArchiveEntry) error {
	if e.ID == "" { return ErrInvalid }
	if e.Priority <= 0 { return ErrInvalid }
	return nil
}
