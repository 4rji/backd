package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	psnet "github.com/shirou/gopsutil/v3/net"
	"github.com/shirou/gopsutil/v3/process"
)

var logger *log.Logger

func init() {
	if os.Geteuid() != 0 {
		exe, _ := os.Executable()
		exe, _ = filepath.EvalSymlinks(exe)
		cmd := exec.Command("sudo", append([]string{"-E", exe}, os.Args[1:]...)...)
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
		_ = cmd.Run()
		os.Exit(0)
	}
	f, err := os.OpenFile("backd.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		logger = log.New(os.Stdout, "", 0)
	} else {
		mw := io.MultiWriter(os.Stdout, f)
		logger = log.New(mw, "", 0) // <<< sin fecha/hora automáticas
	}
}

/* colores ANSI */
var (
	RED     = "\033[31m"
	GREEN   = "\033[32m"
	YELLOW  = "\033[33m"
	BLUE    = "\033[34m"
	MAGENTA = "\033[35m"
	RESET   = "\033[0m"
)

var EXCLUDED = []string{"firefox", "chrome", "google-chrome"}

type ConnInfo struct {
	Proc   *process.Process
	Name   string
	Pid    int32
	Remote string
	User   string
}

func main() {
	infos := collectConnections()
	if len(infos) == 0 {
		logger.Println("No se encontraron conexiones activas")
		return
	}
	for i, info := range infos {
		logger.Printf("[%d] %s%s%s (PID %d) Remote: %s User: %s\n", i, BLUE, info.Name, RESET, info.Pid, info.Remote, info.User)
	}
	fmt.Print("Seleccione el índice del proceso a monitorear: ")
	var choice int
	if _, err := fmt.Scan(&choice); err != nil {
		logger.Printf("Entrada inválida: %v\n", err)
		return
	}
	if choice < 0 || choice >= len(infos) {
		logger.Println("Selección fuera de rango")
		return
	}
	monitorProcess(infos[choice])
}

func collectConnections() []ConnInfo {
	conns, err := psnet.Connections("inet")
	if err != nil {
		logger.Printf("%sError: %v%s\n", RED, err, RESET)
		return nil
	}
	var infos []ConnInfo
	for _, c := range conns {
		if c.Status != "ESTABLISHED" || c.Raddr.IP == "127.0.0.1" {
			continue
		}
		p, err := process.NewProcess(c.Pid)
		if err != nil {
			continue
		}
		name, _ := p.Name()
		if contains(EXCLUDED, strings.ToLower(name)) {
			continue
		}
		user, _ := p.Username()
		infos = append(infos, ConnInfo{
			Proc:   p,
			Name:   name,
			Pid:    c.Pid,
			Remote: fmt.Sprintf("%s:%d", c.Raddr.IP, c.Raddr.Port),
			User:   user,
		})
	}
	return infos
}

func monitorProcess(info ConnInfo) {
	logger.Printf("Monitoreando %s (PID %d). Presiona Ctrl+C para salir.\n", info.Name, info.Pid)
	pidStr := fmt.Sprint(info.Pid)
	cmd := exec.Command("lsof", "-i", "-p", pidStr, "-r", "1")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		logger.Printf("Error ejecutando monitor: %v\n", err)
	}
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
