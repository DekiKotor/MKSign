package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Run the production PowerShell writer, snapshot and restore actions against a
// unique disposable key in HKCU Registry32, never JavaSoft or real user data.
func TestNativeRegistryBackupWindowsRoundtrip(t *testing.T) {
	sub := fmt.Sprintf(`Software\MKSign-Test-%d-%d`, os.Getpid(), time.Now().UnixNano())
	prefix := fmt.Sprintf("$ErrorActionPreference='Stop'\n$sub='%s'\n$h=[Microsoft.Win32.RegistryKey]::OpenBaseKey('CurrentUser','Registry32')\n", sub)
	ps := func(body string) {
		t.Helper()
		if err := runNativeRegistryPowerShell(prefix + body); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		if err := runNativeRegistryPowerShell(prefix + `$h.DeleteSubKeyTree($sub,$false);$h.Close()`); err != nil {
			t.Error(err)
		}
	})
	ps(`$k=$h.CreateSubKey($sub);$k.SetValue('deployment.expiration.decision.11.291.2','block','String');$k.SetValue('unmanaged','keep','String');$k.Close();$k=$h.CreateSubKey("$sub\pending");$k.SetValue('deployment.expiration.decision.timestamp.11.291.2','','String');$k.Close();$h.Close()`)
	root := t.TempDir()
	backup := filepath.Join(root, "native-java-registry-backup.json")
	for _, legacy := range []bool{false, true} {
		restore, err := stageNativeJavaRegistryForSubkey(root, sub)
		if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(backup)
		if err != nil {
			t.Fatal(err)
		}
		var rows []struct {
			Path, Name, Kind string
			Exists           bool
			Value            json.RawMessage
		}
		if err := json.Unmarshal(data, &rows); err != nil {
			t.Fatal(err)
		}
		missing := 0
		for i := range rows {
			if !rows[i].Exists {
				missing++
				if string(rows[i].Value) != "null" {
					t.Fatalf("fresh absent value is not null: %s", rows[i].Value)
				}
				if legacy {
					rows[i].Value = json.RawMessage(`{}`)
				}
			}
		}
		if missing != 6 {
			t.Fatalf("unexpected missing count %d", missing)
		}
		if legacy {
			data, err = json.Marshal(rows)
			if err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(backup, data, 0600); err != nil {
				t.Fatal(err)
			}
		}
		ps(`$k=$h.OpenSubKey($sub);if(($k.GetValueNames() -contains 'deployment.expiration.check.enabled') -or $k.GetValue('deployment.expiration.decision.11.291.2') -cne 'block' -or $k.GetValue('unmanaged') -cne 'keep'){throw 'snapshot changed native decision'};$k.Close();$h.Close()`)
		// Simulate native writes after snapshot on the disposable key only.
		ps(`$k=$h.OpenSubKey($sub,$true);$k.SetValue('deployment.expiration.decision.11.291.2','later','String');$k.SetValue('deployment.expiration.check.enabled','true','String');$k.Close();$h.Close()`)
		if err := restore(); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(backup); !os.IsNotExist(err) {
			t.Fatalf("verified backup not removed: %v", err)
		}
		ps(`$k=$h.OpenSubKey($sub);if(($k.GetValueNames() -contains 'deployment.expiration.check.enabled') -or $k.GetValue('deployment.expiration.decision.11.291.2') -cne 'block' -or $k.GetValue('unmanaged') -cne 'keep'){throw 'restore root verification failed'};$k.Close();$k=$h.OpenSubKey("$sub\pending");if(!($k.GetValueNames() -contains 'deployment.expiration.decision.timestamp.11.291.2') -or $k.GetValue('deployment.expiration.decision.timestamp.11.291.2') -cne ''){throw 'restore pending verification failed'};$k.Close();$h.Close()`)
	}
}
