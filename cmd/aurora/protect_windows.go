//go:build windows

package main

import (
	"fmt"
	"log"
	"path/filepath"

	"github.com/johnny4091-allstar/aurora-media-server/internal/safefile"
	"golang.org/x/sys/windows"
)

// protect lets only the system and administrators into the data folder when Aurora runs as
// the Windows service. ProgramData is otherwise readable by every account on the PC, and lets
// them add files: the folder holds sign-in sessions, keys and the database, and a planted
// aurora.db.restore would replace the database at the next start. The tray icon runs as the
// signed-in person, so the port it needs goes in tray.json, which everyone may read.
func protect(dir string, port int) {
	if !isService {
		return
	}
	setDACL(dir, "D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)")
	p := filepath.Join(dir, "tray.json")
	if err := safefile.Write(p, []byte(fmt.Sprintf("{\"port\":%d}\n", port)), 0o644); err != nil {
		log.Printf("tray.json: %v", err)
		return
	}
	setDACL(p, "D:P(A;;FA;;;SY)(A;;FA;;;BA)(A;;FR;;;BU)")
}

func setDACL(path, sddl string) {
	sd, err := windows.SecurityDescriptorFromString(sddl)
	if err != nil {
		log.Printf("protect %s: %v", path, err)
		return
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		log.Printf("protect %s: %v", path, err)
		return
	}
	if err := windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil); err != nil {
		log.Printf("protect %s: %v", path, err)
	}
}
