# Notas

El objetivo es construir una aplicación de línea de comandos con Cobra pero de manera que sea testable.

Empezamos:

```shell
mkdir greeter && cd greeter
go mod init github.com/xaviatwork/greeter
go get -u github.com/spf13/cobra@latest # Descarga la última versión de Cobra
```

La estructura recomendada por Gemini es:

```console
greeter/
├── main.go
└── cmd/
    ├── root.go
    └── root_test.go
```

Ok, una vez creados los ficheros (vacíos), como le he pedido usar TDD (test driven development), empezamos con el test.

La clave para poder testear los *comandos* de Cobra es crear *constructores* que devuelvan el `cobra.Command`, en vez de definirlos como variables globales.

## Definir el test

```go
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
        t.Fatal("unexpected error: %v", err)
    }

    want := "Hello Gopher\n"
    if got := out.String(); got != want {
        t.Errorf("got %q but want %q", got, want)
    }
}
```

Empezamos definiendo el test. La aplicación *greeter* devolverá un saludo si se le pasa un parámetro, en el clásico estilo de "Hello World!"; si se le pasa un parámetro `--loud` devuelve el mensaje en mayúsculas.

El objetivo es aprender cómo desarrollar -y testear- la aplicación, no desarrollar una aplicación complicada.

En este momento, como la función `NewRootCmd()` no existe, el test falla, que siempre es el punto de partida de TDD:

```shell
$ go test ./...
?       github.com/xaviatwork/greeter   [no test files]
# github.com/xaviatwork/greeter/cmd [github.com/xaviatwork/greeter/cmd.test]
cmd/root_test.go:10:9: undefined: NewRootCmd
FAIL    github.com/xaviatwork/greeter/cmd [build failed]
FAIL
```

> commit #fdb902a

### Hacer que el test pase

Escribimos la mínima cantidad de código para que el test pase.

```go
func NewRootCmd() *cobra.Command {
    cmd := &cobra.Command{
        Use:   "greeter [name]",
        Short: "Prints a friendly greeting",
        Args:  cobra.ExactArgs(1),
        RunE: func(cmd *cobra.Command, args []string) error {
            _, err := fmt.Fprintf(cmd.OutOrStdout(), "Hello, %s!\n", args[0])
            return err
        },
    }
    return cmd
}
```

Ahora el test debería pasar (*)

> He tenido que añadir la coma entre el "Hello" y el nombre.

```shell
$ go test ./...
?       github.com/xaviatwork/greeter   [no test files]
ok      github.com/xaviatwork/greeter/cmd       0.062s
```

> Commit: #145e080

Ahora que tenemos la funcionalidad básica de la aplicación, vamos a añadir nuevos tests para validar los siguientes comportamientos:

1. Añadiremos `--load` / `-l` que hace que el saludo se muestre (devuelva) en mayúsculas.
1. Que se devuelve un error cuando no se proporciona ningún nombre en la CLI.

> Antes de continuar una de las cosas **clave** a la hora de poder *testear* los comandos de la aplicación es que tenemos que devolver la salida hacia un `io.Writer`, por lo que no debemos usar **nunca** `fmt.Println()` ni nada parecido; la gracia está en que usando `fmt.Fprintln()`, por ejemplo, podemos escribir hacia `os.Stdout()` o podemos capturar la salida en un `bytes.Buffer` (que implementa `io.Writer`) de manera que podemos capturar la salida esperada con la obtenida en los tests.

## *Table tests*

Ahora vemos a modificar el contenido del fichero `root_test.go`; usaremos *table tests* para probar todos los casos posibles; tanto los anteriores como los nuevos con el *flag* `--load`.

Como antes, empezamos definiendo el test (sabiendo que fallará):

```go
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
```

Y efectivamente, falla:

```shell
$ go test ./...
?       github.com/xaviatwork/greeter   [no test files]
--- FAIL: Test_RootCmd (0.01s)
    --- FAIL: Test_RootCmd/loud_long_flag (0.00s)
        root_test.go:48: Execute() error: unknown flag: --loud, wantErr false
    --- FAIL: Test_RootCmd/loud_short_flag (0.00s)
        root_test.go:48: Execute() error: unknown shorthand flag: 'l' in -l, wantErr false
FAIL
FAIL    github.com/xaviatwork/greeter/cmd       0.066s
FAIL
```

> Commit: #6860cbf

### Hacer que los tests pasen

Para hacer que los nuevos tests pasen, debemos definir el *flag* `--loud`.

Definimos una variable `loud` y si es `true`, convertimos el mensaje de "saludo" a mayúsculas:

```go
func NewRootCmd() *cobra.Command {
    var loud bool

    cmd := &cobra.Command{
        Use:   "greeter [name]",
        Short: "Prints a friendly greeting",
        Args:  cobra.ExactArgs(1),
        RunE: func(cmd *cobra.Command, args []string) error {
            msg := fmt.Sprintf("Hello, %s!", args[0])
            if loud {
                msg = strings.ToUpper(msg)
            }
            _, err := fmt.Fprintln(cmd.OutOrStdout(), msg)
            return err
        },
    }

    cmd.Flags().BoolVarP(&loud, "loud", "l", false, "shout the greet (in uppercase)")
    return cmd
}
```

Validamos que, tras definir el *flag*, los tests pasan:

```shell
$ go test ./...
?       github.com/xaviatwork/greeter   [no test files]
ok      github.com/xaviatwork/greeter/cmd       0.065s
```

> Commit: #34b1de5

## `main.go`

Ahora que la lógica para el comando se ha probado, la funcionalidad de `main.go` es, simplemente, llamar el método `Execute()` del commando `root` y gestionar el *exit code*:

```go
func main() {
    if err := cmd.NewRootCmd().Execute(); err != nil {
        os.Exit(1)
    }
}
```

> Commit: #f0f33c9

## Subcomando: `farewell`

Vamos a añadir un subcomando `farewell`, que también quermeos que acepte el *flag* `--loud`, por lo que vamos a convertir el *flag* "local" en un *flag* persistente (global).

Empezamos escribiendo el test:

```go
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
```

Como el comando `greeter` esperaba un solo parámetro (el *nombre*) y ahora tenemos el subcomando `farewell` y el nombre, los tests fallan.

### Crear la *factory* para el subcomando

En vez de promocionar el *flag* `--load` y convertirlo en una variable global, definimos un `struct` que se encargará de gestionar las opciones compartidas: `NewFarewellCmd(opts *globalOptions)`.

Creamos el fichero `cmd/farewell.go`:

```go
func NewFarewellCmd(opts *globalOptions) *cobra.Command {
    return &cobra.Command{Use: "farewell [name]",
        Short: "Prints a friendly farewell",
        Args:  cobra.ExactArgs(1),
        RunE: func(cmd *cobra.Command, args []string) error {
            msg := fmt.Sprintf("Goodbye, %s!", args[0])
            if opts.loud {
                msg = strings.ToUpper(msg)
            }
            _, err := fmt.Fprintln(cmd.OutOrStdout(), msg)
            return err
        },
    }
}
```

En el fichero `root.go` definiremos el *struct* `globalOptions`:

```go
type globalOptions struct {
    loud bool
}
```

También tenemos que cambiar la definición y el uso del *flag* `--loud` y añadir el subcomando `farewellp`:

```go
func NewRootCmd() *cobra.Command {
    opts := &globalOptions{}

    cmd := &cobra.Command{
        Use:   "greeter [name]",
        Short: "Prints a friendly greeting",
        Args:  cobra.ExactArgs(1),
        RunE: func(cmd *cobra.Command, args []string) error {
            msg := fmt.Sprintf("Hello, %s!", args[0])
            if opts.loud {
                msg = strings.ToUpper(msg)
            }
            _, err := fmt.Fprintln(cmd.OutOrStdout(), msg)
            return err
        },
    }

    cmd.PersistentFlags().BoolVarP(&opts.loud, "loud", "l", false, "shout the greet (in uppercase)") // now it's a PersistentFlag (it was a Flag before)
    // Add subcommands
    cmd.AddCommand(NewFarewellCmd(opts)) // adding the 'farewell' subcommand
    return cmd
}
```

Una vez actualizado el código, podemos comproar que los tests vuelven a pasar:

```shell
$ go test ./...
?       github.com/xaviatwork/greeter   [no test files]
ok      github.com/xaviatwork/greeter/cmd       0.072s
```
