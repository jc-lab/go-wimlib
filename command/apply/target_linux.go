//go:build linux
// +build linux

package apply

import (
	"github.com/jc-lab/go-wimlib/model"
	"github.com/pkg/errors"
	"gopkg.in/ro-ag/posix.v1"
	"os"
	"syscall"
)

func checkTarget(target string) (model.WimlibExtractFlag, error) {
	stat, err := os.Stat(target)
	if err != nil {
		return 0, errors.Wrapf(err, "could not stat target %s", target)
	}
	detail := stat.Sys().(*syscall.Stat_t)
	mode := posix.ModeT(detail.Mode)
	if mode.S_ISBLK() || mode.S_ISREG() {
		return model.WIMLIB_EXTRACT_FLAG_NTFS, nil
	}
	return 0, nil
}
