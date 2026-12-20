package mc

import (
	"context"
	"errors"
	"github.com/OpenVCP/ovc/internal/client"
	"github.com/OpenVCP/ovc/internal/validation"
	"strconv"
	"strings"
)

const Help = `Máquinas locais
  ovc mc list [--output table|json|yaml]
  ovc mc create NOME --image IMAGEM --cpu VCPUS --memory MIB [--disk 20G]
  ovc mc create NOME IMAGEM VCPUS MEMORIA_MIB [DISCO_MIB]
  ovc mc start NOME       (primeiro plano)
  ovc mc status NOME
  ovc mc pause NOME
  ovc mc resume NOME
  ovc mc shutdown NOME    (solicitação ACPI)`

func number(raw string, min, max uint64) (string, error) {
	n, err := strconv.ParseUint(raw, 10, 32)
	if err != nil || n < min || n > max {
		return "", errors.New("valor numérico inválido")
	}
	return strconv.FormatUint(n, 10), nil
}

func create(args []string) ([]string, error) {
	if len(args) > 0 && strings.HasPrefix(args[0], "--") {
		values := map[string]string{}
		for len(args) > 0 {
			key := args[0]
			switch key {
			case "--image", "--cpu", "--memory", "--disk":
			case "--node", "--network":
				return nil, errors.New(key + " indisponível no Engine local")
			default:
				return nil, errors.New("opção de criação desconhecida")
			}
			if len(args) < 2 || args[1] == "" || values[key] != "" {
				return nil, errors.New("opção repetida ou sem valor")
			}
			values[key] = args[1]
			args = args[2:]
		}
		args = []string{values["--image"], values["--cpu"], values["--memory"]}
		if disk := values["--disk"]; disk != "" {
			if strings.HasSuffix(disk, "G") {
				gib, err := strconv.ParseUint(strings.TrimSuffix(disk, "G"), 10, 16)
				if err != nil || gib > 1024 {
					return nil, errors.New("disco inválido")
				}
				disk = strconv.FormatUint(gib*1024, 10)
			}
			args = append(args, disk)
		}
	}
	if (len(args) != 3 && len(args) != 4) || !validation.Name(args[0]) {
		return nil, errors.New("use ovc mc create --help")
	}
	cpu, e1 := number(args[1], 1, 16)
	memory, e2 := number(args[2], 256, 32768)
	if e1 != nil || e2 != nil {
		return nil, errors.New("CPU de 1 a 16 e memória de 256 a 32768 MiB")
	}
	result := []string{args[0], cpu, memory}
	if len(args) == 4 {
		size, err := number(args[3], 16, 1048576)
		if err != nil {
			return nil, errors.New("disco de 16 a 1048576 MiB")
		}
		result = append(result, size)
	}
	return result, nil
}

func Run(ctx context.Context, e client.Engine, args []string) error {
	if len(args) >= 2 && validation.Name(args[1]) {
		if args[0] == "create" {
			opts, err := create(args[2:])
			if err != nil {
				return err
			}
			return e.Execute(ctx, append([]string{"machine", "create", args[1]}, opts...)...)
		}
		if len(args) == 2 {
			switch args[0] {
			case "status":
				return e.Execute(ctx, "status", "machine", args[1])
			case "start", "pause", "resume", "shutdown":
				return e.Execute(ctx, "machine", args[0], args[1])
			}
		}
	}
	return errors.New("use ovc mc --help")
}
