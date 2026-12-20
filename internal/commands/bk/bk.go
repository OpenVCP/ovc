package bk

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"syscall"
)

func Run(out io.Writer, args []string, store string) error {
	if len(args) == 0 || len(args) == 1 && (args[0] == "help" || args[0] == "--help" || args[0] == "backup") || len(args) == 2 && args[0] == "backup" && (args[1] == "help" || args[1] == "--help") {
		fmt.Fprintln(out, "OpenVCP Backup — terminal interno do appliance\n  ovc sys version\n  ovc sys uptime\n  ovc sys hostname get\n  ovc hw cpu info\n  ovc hw memory info\n  ovc bk storage\n  ovc tui [--once]")
		return nil
	}
	if len(args) != 2 || args[0] != "backup" || args[1] != "storage" {
		return errors.New("comando indisponível no OpenVCP Backup")
	}
	var fs syscall.Statfs_t
	if err := syscall.Statfs(store, &fs); err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(map[string]any{"path": store, "availableBytes": fs.Bavail * uint64(fs.Bsize), "totalBytes": fs.Blocks * uint64(fs.Bsize)})
}
