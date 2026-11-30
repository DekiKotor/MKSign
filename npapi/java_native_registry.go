package main

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode/utf16"
)

const nativeRegistrySubkey = `Software\JavaSoft\DeploymentProperties`

const javaRegistryScript = `
$ErrorActionPreference='Stop'
$pref='deployment.expiration.check.enabled'
$names=@($pref)+@('','timestamp.','suppression.'|ForEach-Object {"deployment.expiration.decision.${_}11.291.2"})
$h=[Microsoft.Win32.RegistryKey]::OpenBaseKey('CurrentUser','Registry32')
function Restore {
 if (!(Test-Path -LiteralPath $backup)) {throw 'Missing registry backup'}
 $saved=Get-Content -LiteralPath $backup -Raw | ConvertFrom-Json
 foreach($r in $saved){
  $k=$h.OpenSubKey($r.Path,$true)
  if(!$k -and $r.Exists){$k=$h.CreateSubKey($r.Path)}
  if($k){
   try{
    if($r.Exists){$k.SetValue($r.Name,[string]$r.Value,[Microsoft.Win32.RegistryValueKind]$r.Kind)}
    else{$k.DeleteValue($r.Name,$false)}
   }finally{$k.Close()}
  }
 }
 foreach($r in $saved){
  $k=$h.OpenSubKey($r.Path)
  try{
   $has=$null -ne $k -and $k.GetValueNames() -contains $r.Name
   if(($has -ne $r.Exists) -or ($has -and ($k.GetValue($r.Name) -cne $r.Value -or [string]$k.GetValueKind($r.Name) -ne $r.Kind))){throw 'Registry restore verification failed'}
  }finally{if($k){$k.Close()}}
 }
 Remove-Item -LiteralPath $backup
}
if($action -eq 'restore'){Restore;return}
if($action -eq 'snapshot'){
if(Test-Path -LiteralPath $backup){throw 'Previous registry backup exists; recover before launch'}
$records=@(foreach($path in $sub,"$sub\pending"){
 $k=$h.OpenSubKey($path)
 foreach($n in $names){
  $has=$null -ne $k -and $k.GetValueNames() -contains $n
  if($has -and $k.GetValueKind($n) -ne 'String'){throw 'Unexpected Java registry value type'}
  $value=$null
  if($has){$value=[string]$k.GetValue($n)}
  [pscustomobject]@{Path=$path;Name=$n;Exists=$has;Value=$value;Kind='String'}
 }
 if($k){$k.Close()}
})
$f=[IO.File]::Open($backup,[IO.FileMode]::CreateNew)
try{$w=New-Object IO.StreamWriter($f);$w.Write(($records | ConvertTo-Json -Depth 4));$w.Flush();$f.Flush($true)}finally{$f.Dispose()}
return
}
throw 'Invalid registry operation'
`

// A recovery file must be exactly the eight values the launcher owns. Reject
// malformed, duplicate, unknown, or non-string entries before registry writes.
func validateNativeRegistryBackup(data []byte) error {
	return validateNativeRegistryBackupForSubkey(data, nativeRegistrySubkey)
}

func validateNativeRegistryBackupForSubkey(data []byte, sub string) error {
	type record struct {
		Path, Name, Kind string
		Exists           *bool
		Value            json.RawMessage
	}
	var entries []record
	d := json.NewDecoder(bytes.NewReader(bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})))
	d.DisallowUnknownFields()
	if err := d.Decode(&entries); err != nil {
		return err
	}
	var extra any
	if d.Decode(&extra) != io.EOF || len(entries) != 8 {
		return errors.New("invalid native registry backup record count or trailing data")
	}
	names := map[string]bool{"deployment.expiration.check.enabled": true, "deployment.expiration.decision.11.291.2": true, "deployment.expiration.decision.timestamp.11.291.2": true, "deployment.expiration.decision.suppression.11.291.2": true}
	seen := map[string]bool{}
	for _, r := range entries {
		key := r.Path + "|" + r.Name
		if (r.Path != sub && r.Path != sub+`\pending`) || !names[r.Name] || r.Kind != "String" || r.Exists == nil || seen[key] {
			return errors.New("unexpected native registry backup record")
		}
		// Windows PowerShell 5.1 serialized the old writer's absent value as
		// an empty object. It is harmless ONLY when Exists is false. Never
		// coerce a present registry value or accept arbitrary objects.
		if len(r.Value) == 0 {
			return errors.New("missing native registry backup value")
		}
		if *r.Exists {
			var value *string
			if json.Unmarshal(r.Value, &value) != nil || value == nil {
				return errors.New("present native registry value is not a string")
			}
		} else if !bytes.Equal(bytes.TrimSpace(r.Value), []byte("null")) {
			var empty map[string]json.RawMessage
			if json.Unmarshal(r.Value, &empty) != nil || empty == nil || len(empty) != 0 {
				return errors.New("absent native registry value must be null or legacy empty object")
			}
		}
		seen[key] = true
	}
	return nil
}
func readNativeRegistryBackup(path, sub string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() > 32<<10 {
		return errors.New("invalid registry backup file")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return validateNativeRegistryBackupForSubkey(data, sub)
}

// Caller holds the desktop session mutex. A surviving named Java/browser job
// prevents recovery even if an earlier launcher no longer has a run.lock.
func recoverNativeJavaRegistry(root string, idle func() (bool, error)) error {
	backup := filepath.Join(root, "native-java-registry-backup.json")
	if _, err := os.Lstat(backup); os.IsNotExist(err) {
		return nil
	} else if err != nil {
		return err
	}
	ok, err := idle()
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("owned browser/Java job still active; native registry recovery refused")
	}
	return runNativeRegistry(backup, true)
}
func stageNativeJavaRegistry(root string) (func() error, error) {
	return stageNativeJavaRegistryForSubkey(root, nativeRegistrySubkey)
}

// Snapshot only: respect native browser/expiration decisions at startup.
// Restore the selected user values after verified job drain; old backups
// from RC12 remain recoverable. Tests use a disposable HKCU subkey.
func stageNativeJavaRegistryForSubkey(root, sub string) (func() error, error) {
	backup := filepath.Join(root, "native-java-registry-backup.json")
	if err := runNativeRegistryAction(backup, sub, "snapshot"); err != nil {
		return nil, err
	}
	if err := readNativeRegistryBackup(backup, sub); err != nil {
		return nil, err
	}
	return func() error { return runValidatedNativeRegistryAction(backup, sub, "restore") }, nil
}
func runNativeRegistry(backup string, restore bool) error {
	if !restore {
		return errors.New("registry staging requires a validated snapshot")
	}
	return runValidatedNativeRegistryAction(backup, nativeRegistrySubkey, "restore")
}
func runValidatedNativeRegistryAction(backup, sub, action string) error {
	if err := readNativeRegistryBackup(backup, sub); err != nil {
		return fmt.Errorf("native Java registry backup validation: %w", err)
	}
	return runNativeRegistryAction(backup, sub, action)
}
func runNativeRegistryAction(backup, sub, action string) error {
	quote := func(s string) string { return strings.ReplaceAll(s, "'", "''") }
	ps := fmt.Sprintf("$backup='%s';$sub='%s';$action='%s'\n", quote(backup), quote(sub), quote(action)) + javaRegistryScript
	return runNativeRegistryPowerShell(ps)
}
func runNativeRegistryPowerShell(ps string) error {
	u := utf16.Encode([]rune(ps))
	b := make([]byte, len(u)*2)
	for i, v := range u {
		binary.LittleEndian.PutUint16(b[i*2:], v)
	}
	powershell := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	out, err := exec.Command(powershell, "-NoProfile", "-NonInteractive", "-EncodedCommand", base64.StdEncoding.EncodeToString(b)).CombinedOutput()
	if err != nil {
		return fmt.Errorf("native Java registry operation: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// Capture only the final decision, before restoring the original eight values.
// No raw registry values, credentials, or trace content are written to the log.
func reportNativeExpirationState(dir string) {
	path := filepath.Join(dir, "native-expiration-final.json")
	defer os.Remove(path)
	if err := runNativeRegistryAction(path, nativeRegistrySubkey, "snapshot"); err != nil {
		log.Print("JAVA_EXPIRATION_FINAL_STATE unavailable")
		return
	}
	data, err := os.ReadFile(path)
	if err != nil || validateNativeRegistryBackup(data) != nil {
		log.Print("JAVA_EXPIRATION_FINAL_STATE unavailable")
		return
	}
	if javaInitializationNotice(nil, bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})) == "expiration-block" {
		log.Print("JAVA_EXPIRATION_FINAL_STATE block=true native_decision_preserved_until_cleanup=true")
	} else {
		log.Print("JAVA_EXPIRATION_FINAL_STATE block=false")
	}
}
