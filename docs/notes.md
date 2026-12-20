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

