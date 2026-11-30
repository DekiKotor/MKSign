package main

import "errors"

func validateJavaAcceptancePlatform() error {
	return errors.New("MKSign institutional Java mode requires Windows")
}

func javaAcceptancePrivilegeEvent() string { return "JAVA_ACCEPTANCE_PRIVILEGE_UNKNOWN" }
