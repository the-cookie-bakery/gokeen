package blenderasset

import "fmt"
import "strings"

type Report struct {
	File        string       `json:"file"`
	Asset       string       `json:"asset,omitempty"`
	Diagnostics []Diagnostic `json:"diagnostics"`
}

func (r Report) HasErrors() bool {

	for _, d := range r.Diagnostics {
		if d.Severity == SeverityError {
			return true
		}
	}
	return false

}

func (r Report) Error() string {

	var b strings.Builder
	for _, d := range r.Diagnostics {
		if d.Severity == SeverityError {
			fmt.Fprintf(&b, "\n  %s", d.String())
		}
	}
	return b.String()

}
