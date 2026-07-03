package tunnelservice

import (
	"os"
	"path/filepath"
	"runtime"
)

// resolveTunnelCliExecutable finds the tunnel helper next to the host process.
// Desktop builds may ship HiddifyCli.exe and/or a rebranded LemiVPNCli.exe.
func resolveTunnelCliExecutable(binFolder string) string {
	candidates := tunnelCliCandidates()
	for _, name := range candidates {
		path := filepath.Join(binFolder, name)
		if _, err := os.Stat(path); err == nil {
			abspath, _ := filepath.Abs(path)
			return abspath
		}
	}
	fallback := filepath.Join(binFolder, candidates[0])
	abspath, _ := filepath.Abs(fallback)
	return abspath
}

func tunnelCliCandidates() []string {
	switch runtime.GOOS {
	case "windows":
		// LemiVPN desktop build ships the helper as LemiVPNCli.exe (see windows/CMakeLists.txt).
		return []string{"LemiVPNCli.exe"}
	default:
		return []string{"HiddifyCli"}
	}
}
