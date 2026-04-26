package main
import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
)

// Docker             run image <cmd> <params>
// sudo ./mycontainer run image <cmd> <params>

func main() {
	// Om det inte finns tillräckliga argument för att köra containern, stoppa...
	if len(os.Args) < 3 {
    fmt.Println("Usage: ./mycontainer run <image-path> <command> <args (optional)>")
    os.Exit(1)
}	
	// Vilket kommando ska köras, run först, child körs som återkoppling efter run har satt upp containerns förutsättningar
	switch os.Args[1] {
	case "run":
		run()

	case "child":
		child()

	default:
		panic("bad command")
	}
}

func run() {
	imagePath := os.Args[2] // Sökvägen till container-avbilden
	tempDir := "./temp_root"

	os.MkdirAll(tempDir, 0755)

	fmt.Println("Packar upp image...")
	untarCmd := exec.Command("tar", "-xzf", imagePath, "-C", tempDir, "--strip-components=1")
	must(untarCmd.Run())
	
	// Förbereder containern
	cmd := exec.Command("/proc/self/exe", append([]string{"child", tempDir}, os.Args[3:]...)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr {
		Cloneflags: syscall.CLONE_NEWUTS | syscall.CLONE_NEWPID | syscall.CLONE_NEWNS,
		Unshareflags: syscall.CLONE_NEWNS,
	}
	must(cmd.Run())
}

func child() {
	// Sortera ut argumenten i deras betydelse
	containerImage := os.Args[2]
	containerCmd := os.Args[3]
	containerArgs := os.Args[4:]

	// Sätt hostname i containern
	must(syscall.Sethostname([]byte("anteman-container")))
	// Sätt containerns avbild som root
	must(syscall.Chroot(containerImage))
	// Gå till root i avbilden
	must(syscall.Chdir("/"))
	// Montera proc-mappen så att den kan användas till att registrera processer 
	must(syscall.Mount("proc", "proc", "proc", 0, ""))

	cmd := exec.Command(containerCmd, containerArgs...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	
	cgrps()

	must(cmd.Run())

	must(syscall.Unmount("/proc", 0))
}

func cgrps() {
	cgroups := "/sys/fs/cgroup/"
	containerGroup := filepath.Join(cgroups, "anders")
	
	err := os.Mkdir(containerGroup, 0755)
	if err != nil && !os.IsExist(err) {
		panic(err)
	}

	// Begränsa antalet processer till 20
	must(os.WriteFile(filepath.Join(containerGroup, "pids.max"), []byte("20"), 0700))

	must(os.WriteFile(filepath.Join(containerGroup, "cgroup.procs"), []byte(strconv.Itoa(os.Getpid())), 0700))
}

func must(err error) {
	if err != nil  {
		panic(err)
	}
}
