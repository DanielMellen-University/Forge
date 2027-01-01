package cache

import (
	"errors"
	"io/fs"
	"testing"
)

func TestClassifyOnlyLockStorageAccessErrors(t *testing.T) {
	tests := []struct {
		name  string
		cause error
		want  bool
	}{
		{"mkdir denied", &fs.PathError{Op: "mkdir", Path: "synthetic-locks", Err: fs.ErrPermission}, true},
		{"open denied", &fs.PathError{Op: "open", Path: "synthetic-lock", Err: fs.ErrPermission}, true},
		{"lstat denied", &fs.PathError{Op: "lstat", Path: "synthetic-lock", Err: fs.ErrPermission}, false},
		{"lock denied", fs.ErrPermission, false},
		{"open I/O failure", &fs.PathError{Op: "open", Path: "synthetic-lock", Err: errors.New("synthetic I/O error")}, false},
		{"invalid lock path", errors.New("cache lock is not a regular file"), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := classifyLockStorageError(tc.cause)
			var denied *lockStorageUnavailable
			if got := errors.As(err, &denied); got != tc.want || !errors.Is(err, tc.cause) {
				t.Fatalf("classified %v, want %v, err %v", got, tc.want, err)
			}
		})
	}
}
