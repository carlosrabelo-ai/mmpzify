package cli

import (
	"fmt"
	"io"

	"github.com/carlosrabelo/mmpzify/mmpzify/internal/diag"
)

func printDiagnostics(w io.Writer, diagnostics []diag.Diagnostic) {
	for _, diagnostic := range diagnostics {
		fmt.Fprintf(w, "mmpzify: %s: %s\n", diagnostic.Code, diagnostic.Message)
	}
}

func exitCodeForDiagnostics(diagnostics []diag.Diagnostic) int {
	for _, diagnostic := range diagnostics {
		switch diagnostic.Code {
		case "E_INPUT_TOO_LARGE", "E_ROW_LIMIT", "E_XML_TOO_LARGE":
			return 7
		}
	}
	for _, diagnostic := range diagnostics {
		if diagnostic.Severity == diag.Error {
			return 4
		}
	}
	return 0
}

func promoteStrictWarnings(diagnostics []diag.Diagnostic) {
	for i := range diagnostics {
		if diagnostics[i].Severity == diag.Warning {
			diagnostics[i].Severity = diag.Error
		}
	}
}
