package cmd

import (
	"bytes"
	"testing"
)

func Test_RootCmd_DefaultGreeting(t *testing.T) {
	// Setup
	cmd := NewRootCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)                // especificamos que la salida de los comandos se redirija aquí
	cmd.SetArgs([]string{"Gopher"}) // parámetros que pasaremos al comando

	// Act
	err := cmd.Execute()

	// Assert
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := "Hello, Gopher!\n"
	if got := out.String(); got != want {
		t.Errorf("got %q but want %q", got, want)
	}
}
