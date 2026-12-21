package ct

import (
	"context"
	"errors"
	"github.com/OpenVCP/ovc/internal/client"
	"github.com/OpenVCP/ovc/internal/validation"
)

const Help = `Contêineres locais
  ovc ct list [--output table|json|yaml]
  ovc ct create NOME --rootfs CAMINHO
  ovc ct start NOME
  ovc ct status NOME
  ovc ct shutdown NOME
  ovc ct force-stop NOME --yes  (interrupção imediata)`

func Run(ctx context.Context, e client.Engine, args []string) error {
	if len(args) >= 2 && validation.Name(args[1]) {
		if args[0] == "create" {
			if len(args) != 4 || args[2] != "--rootfs" || args[3] == "" {
				return errors.New("use ovc ct create NOME --rootfs CAMINHO")
			}
			return e.Execute(ctx, "container", "create", args[1], args[3])
		}
		if args[0] == "force-stop" {
			if len(args) != 3 || args[2] != "--yes" {
				return errors.New("interrupção imediata exige confirmação --yes")
			}
			return e.Execute(ctx, "container", "force-stop", args[1])
		}
		if len(args) == 2 {
			switch args[0] {
			case "status":
				return e.Execute(ctx, "status", "container", args[1])
			case "start", "shutdown":
				return e.Execute(ctx, "container", args[0], args[1])
			}
		}
	}
	return errors.New("use ovc ct --help")
}
