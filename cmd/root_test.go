package cmd

import (
	"bytes"
	"testing"
)

func Test_RootCmd(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    string
		wantErr bool
	}{
		{
			name: "default greeting",
			args: []string{"Gopher"},
			want: "Hello, Gopher!\n",
		},
		{
			name: "loud long flag",
			args: []string{"--loud", "Gopher"},
			want: "HELLO, GOPHER!\n",
		},
		{
			name: "loud short flag",
			args: []string{"-l", "Gopher"},
			want: "HELLO, GOPHER!\n",
		},
		{
			name:    "mising name argument",
			args:    []string{},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Setup
			cmd := NewRootCmd()
			var out bytes.Buffer
			cmd.SetOut(&out)
			cmd.SetErr(&out)
			cmd.SetArgs(tc.args)
			// Act
			err := cmd.Execute()
			if (err != nil) != tc.wantErr {
				t.Fatalf("Execute() error: %v, wantErr %v", err, tc.wantErr)
			}
			// Assert
			if !tc.wantErr && out.String() != tc.want {
				t.Errorf("got %q but want %v", out.String(), tc.want)
			}
		})
	}
}

func Test_FarewellSubCommand(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    string
		wantErr bool
	}{
		{
			name: "default farewell",
			args: []string{"farewell", "Gopher"},
			want: "Goodbye, Gopher!\n",
		},
		{
			name: "loud flag before subcommand",
			args: []string{"--loud", "farewell", "Gopher"},
			want: "GOODBYE, GOPHER!\n",
		},
		{
			name: "loud flag after subcommand",
			args: []string{"farewell", "-l", "Gopher"},
			want: "GOODBYE, GOPHER!\n",
		},
		{
			name:    "missing name argument",
			args:    []string{"farewell"},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cmd := NewRootCmd()
			var out bytes.Buffer
			cmd.SetOut(&out)
			cmd.SetErr(&out)
			cmd.SetArgs(tc.args)

			err := cmd.Execute()
			if (err != nil) != tc.wantErr {
				t.Fatalf("Execute() error = %v, wantErr %v", err, tc.wantErr)
			}

			if !tc.wantErr && out.String() != tc.want {
				t.Errorf("got %q, want %q", out.String(), tc.want)
			}
		})
	}
}

// func Test_RootCmd_DefaultGreeting(t *testing.T) {
// 	// Setup
// 	cmd := NewRootCmd()
// 	var out bytes.Buffer
// 	cmd.SetOut(&out)                // especificamos que la salida de los comandos se redirija aquí
// 	cmd.SetArgs([]string{"Gopher"}) // parámetros que pasaremos al comando

// 	// Act
// 	err := cmd.Execute()

// 	// Assert
// 	if err != nil {
// 		t.Fatalf("unexpected error: %v", err)
// 	}

// 	want := "Hello, Gopher!\n"
// 	if got := out.String(); got != want {
// 		t.Errorf("got %q but want %q", got, want)
// 	}
// }
