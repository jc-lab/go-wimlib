package version

import (
	"flag"
	"fmt"

	"github.com/jc-lab/go-wimlib/binding"
	"github.com/jc-lab/go-wimlib/command/common"
)

// Version is the go-wimlib version. Release builds set it with
// -ldflags "-X github.com/jc-lab/go-wimlib/command/version.Version=<version>".
var Version = "dev"

type Data struct {
	GoWimlib string `json:"go_wimlib"`
	Wimlib   string `json:"wimlib"`
}

func Main(appFlag *common.AppFlag, args []string) (interface{}, error) {
	flagSet := flag.NewFlagSet(appFlag.AppName, flag.ExitOnError)
	appFlag.InitFlags(flagSet)
	flagSet.Parse(args)

	data := &Data{
		GoWimlib: Version,
		Wimlib:   binding.GetVersionString(),
	}

	if appFlag.Json {
		return data, nil
	}
	fmt.Printf("go-wimlib %s\n", data.GoWimlib)
	fmt.Printf("wimlib    %s\n", data.Wimlib)
	return nil, nil
}
