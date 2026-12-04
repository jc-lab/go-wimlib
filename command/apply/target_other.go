//go:build !linux
// +build !linux

package apply

import "github.com/jc-lab/go-wimlib/model"

func checkTarget(target string) (model.WimlibExtractFlag, error) {
	return 0, nil
}
