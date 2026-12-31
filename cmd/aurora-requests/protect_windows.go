//go:build windows

package main

import (
	"log"

	"golang.org/x/sys/windows"
)

// protect lets only the system and administrators into the data folder: it holds Aurora's
// access key, this server's API key, Radarr/Sonarr keys, mail passwords and sign-in sessions.
// ProgramData is otherwise readable by every account on the PC. Only as the Windows service:
// run by hand, the folder may be one the person's own account must keep using.
func protect(dir string) {
	if !isService {
		return
	}
	sd, err := windows.SecurityDescriptorFromString("D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)")
	if err != nil {
		log.Printf("protect data folder: %v", err)
		return
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		log.Printf("protect data folder: %v", err)
		return
	}
	// The administrators become the owner too: an account that made the folder before Aurora
	// Requests was installed would otherwise stay its owner, and could give itself access again.
	admins, err := windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid)
	if err != nil {
		log.Printf("protect data folder: %v", err)
		return
	}
	if err := windows.SetNamedSecurityInfo(dir, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, admins, nil, dacl, nil); err != nil {
		log.Printf("protect data folder: %v", err)
	}
}
