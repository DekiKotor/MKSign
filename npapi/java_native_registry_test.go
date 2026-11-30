package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestNativeRegistryBackupValidation(t *testing.T) {
	var rows []map[string]any
	for _, path := range []string{`Software\JavaSoft\DeploymentProperties`, `Software\JavaSoft\DeploymentProperties\pending`} {
		for _, name := range []string{"deployment.expiration.check.enabled", "deployment.expiration.decision.11.291.2", "deployment.expiration.decision.timestamp.11.291.2", "deployment.expiration.decision.suppression.11.291.2"} {
			rows = append(rows, map[string]any{"Path": path, "Name": name, "Exists": false, "Value": nil, "Kind": "String"})
		}
	}
	rows[0]["Exists"] = true
	rows[0]["Value"] = "true"
	data, _ := json.Marshal(rows)
	if err := validateNativeRegistryBackup(data); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	path := filepath.Join(root, "native-java-registry-backup.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	// Never invoke PowerShell in these tests: live job must block recovery.
	if err := recoverNativeJavaRegistry(root, func() (bool, error) { return false, nil }); err == nil {
		t.Fatal("active job accepted")
	}
	rows[7]["Name"] = rows[6]["Name"]
	bad, _ := json.Marshal(rows)
	if err := validateNativeRegistryBackup(bad); err == nil {
		t.Fatal("duplicate accepted")
	}
	if err := os.WriteFile(path, bad, 0600); err != nil {
		t.Fatal(err)
	}
	if err := recoverNativeJavaRegistry(root, func() (bool, error) { return true, nil }); err == nil {
		t.Fatal("malformed backup accepted")
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal("backup removed", err)
	}
}

// Captured Windows PowerShell 5.1 backup shape: missing values are {}, while
// present values are strings. Timestamps are synthetic fixture values.
const legacyPowerShellBackup = `[
 {"Path":"Software\\JavaSoft\\DeploymentProperties","Name":"deployment.expiration.check.enabled","Exists":false,"Value":{},"Kind":"String"},
 {"Path":"Software\\JavaSoft\\DeploymentProperties","Name":"deployment.expiration.decision.11.291.2","Exists":true,"Value":"block","Kind":"String"},
 {"Path":"Software\\JavaSoft\\DeploymentProperties","Name":"deployment.expiration.decision.timestamp.11.291.2","Exists":true,"Value":"1700000000","Kind":"String"},
 {"Path":"Software\\JavaSoft\\DeploymentProperties","Name":"deployment.expiration.decision.suppression.11.291.2","Exists":true,"Value":"false","Kind":"String"},
 {"Path":"Software\\JavaSoft\\DeploymentProperties\\pending","Name":"deployment.expiration.check.enabled","Exists":false,"Value":{},"Kind":"String"},
 {"Path":"Software\\JavaSoft\\DeploymentProperties\\pending","Name":"deployment.expiration.decision.11.291.2","Exists":true,"Value":"block","Kind":"String"},
 {"Path":"Software\\JavaSoft\\DeploymentProperties\\pending","Name":"deployment.expiration.decision.timestamp.11.291.2","Exists":true,"Value":"1700000001","Kind":"String"},
 {"Path":"Software\\JavaSoft\\DeploymentProperties\\pending","Name":"deployment.expiration.decision.suppression.11.291.2","Exists":true,"Value":"false","Kind":"String"}
]`

func TestNativeRegistryBackupLegacyPowerShell(t *testing.T) {
	if err := validateNativeRegistryBackup([]byte(legacyPowerShellBackup)); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		exists bool
		value  json.RawMessage
		remove bool
		valid  bool
	}{
		{"absent empty object", false, json.RawMessage(`{  }`), false, true},
		{"absent null", false, json.RawMessage(`null`), false, true},
		{"absent nonempty object", false, json.RawMessage(`{"bad":true}`), false, false},
		{"absent string", false, json.RawMessage(`""`), false, false},
		{"absent number", false, json.RawMessage(`1`), false, false},
		{"absent array", false, json.RawMessage(`[]`), false, false},
		{"present empty string", true, json.RawMessage(`""`), false, true},
		{"present string", true, json.RawMessage(`"block"`), false, true},
		{"present empty object", true, json.RawMessage(`{}`), false, false},
		{"present nonempty object", true, json.RawMessage(`{"a":"b"}`), false, false},
		{"present number", true, json.RawMessage(`123`), false, false},
		{"present null", true, json.RawMessage(`null`), false, false},
		{"missing absent value", false, nil, true, false},
		{"missing present value", true, nil, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var rows []map[string]json.RawMessage
			if err := json.Unmarshal([]byte(legacyPowerShellBackup), &rows); err != nil {
				t.Fatal(err)
			}
			rows[0]["Exists"], _ = json.Marshal(tc.exists)
			if tc.remove {
				delete(rows[0], "Value")
			} else {
				rows[0]["Value"] = tc.value
			}
			data, err := json.Marshal(rows)
			if err != nil {
				t.Fatal(err)
			}
			err = validateNativeRegistryBackup(data)
			if (err == nil) != tc.valid {
				t.Fatalf("valid=%v: %v", tc.valid, err)
			}
		})
	}
}
