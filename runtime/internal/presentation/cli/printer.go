// Package cli is the command line presentation of the runtime.
package cli

import (
	"encoding/json"
	"fmt"
	"io"

	domainerrors "github.com/gfrancodev/a-sdd/runtime/internal/domain/errors"
	"github.com/gfrancodev/a-sdd/runtime/internal/presentation/responses"
)

const (
	formatText = "text"
	formatJSON = "json"
)

// Printer writes responses and failures in the format chosen by the caller.
type Printer struct {
	output io.Writer
	errors io.Writer
	format string
}

// Print writes a response to the standard output.
func (p *Printer) Print(response responses.Response) error {
	return p.write(p.output, response)
}

// Fail writes a failure to the standard error and returns the exit code of its catalog entry.
func (p *Printer) Fail(err error) int {
	_ = p.write(p.errors, responses.ErrorMapper{}.ToResponse(err))
	return domainerrors.From(err).Definition().ExitCode
}

func (p *Printer) write(writer io.Writer, response responses.Response) error {
	if p.format == formatJSON {
		encoder := json.NewEncoder(writer)
		encoder.SetIndent("", "  ")
		encoder.SetEscapeHTML(false)
		return encoder.Encode(response)
	}
	for _, line := range response.Lines() {
		if _, err := fmt.Fprintln(writer, line); err != nil {
			return err
		}
	}
	return nil
}
