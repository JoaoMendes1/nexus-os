package main

import (
	"strings"
	"testing"
)

func TestExecutarSemDatabaseURL(t *testing.T) {
	err := executar(func(string) string { return "" })
	if err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("esperado erro citando DATABASE_URL, veio %v", err)
	}
}
