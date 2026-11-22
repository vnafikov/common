package filesystem

import "os"

const (
	ModeNoPermissions           os.FileMode = 0o000
	ModeRUser                   os.FileMode = 0o400
	ModeRUserRGroup             os.FileMode = 0o440
	ModeRUserRGroupROther       os.FileMode = 0o444
	ModeRXUser                  os.FileMode = 0o500
	ModeRWUser                  os.FileMode = 0o600
	ModeRWUserRGroup            os.FileMode = 0o640
	ModeRWUserRGroupROther      os.FileMode = 0o644
	ModeRWXUser                 os.FileMode = 0o700
	ModeRWXUserRXGroup          os.FileMode = 0o750
	ModeRWXUserRXGroupRXOther   os.FileMode = 0o755
	ModeRWXUserRWXGroupRWXOther os.FileMode = 0o777
)
