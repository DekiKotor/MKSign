package main

func lockDesktopSession(string) (func(), error) { return func() {}, nil }
func previousJobIdle() (bool, error)            { return false, nil }
