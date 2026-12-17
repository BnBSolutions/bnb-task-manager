package api_test

import "fmt"

func fmt_(format string, a ...any) string { return fmt.Sprintf(format, a...) }

type testWriter struct{ t interface{ Log(...any) } }

func (w testWriter) Write(p []byte) (int, error) { w.t.Log(string(p)); return len(p), nil }
