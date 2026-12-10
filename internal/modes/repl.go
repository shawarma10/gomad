package modes

import (
	"io"
	"os"

	"github.com/chzyer/readline"
	"github.com/fatih/color"
	"github.com/shawarma10/gomad/interpreter"
	"github.com/shawarma10/gomad/value"
)

func Repl(interp *interpreter.Interpreter, prompt string) {
	color.Green("Welcome to the Gomad REPL!")
	editor, err := readline.New(prompt)
	if err != nil {
		color.Red("Error while setting up readline: %s", err.Error())
		os.Exit(1)
	}

	for {
		input, err := editor.Readline()
		if err != nil {
			if err == readline.ErrInterrupt {
				continue
			}
			if err == io.EOF {
				color.Blue("Bye")
				return
			}
			color.Red("Error while reading with readline: %s", err.Error())
			os.Exit(1)
		}

		evaluated, err := interp.DoString(input)
		if err != nil {
			if ve, ok := err.(*value.Error); ok && ve.Kind == value.ErrExit {
				os.Exit(ve.Code)
				return
			}
			color.Red(reportError(err))
			continue
		}

		color.Cyan("Evaluates to: %s", evaluated.String())
	}
}

func reportError(err error) string {
	if ve, ok := err.(*value.Error); ok {
		switch ve.Kind {
		case value.ErrParse:
			return "Error while parsing: " + ve.Msg
		case value.ErrTokenize:
			return "Error while tokenizing: " + ve.Msg
		case value.ErrIo:
			return "Error while reading file: " + ve.Msg
		default:
			return "Error while evaluating: " + ve.Msg
		}
	}
	return "Error while evaluating: " + err.Error()
}
