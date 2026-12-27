package blenderasset

import "fmt"

type Diagnostic struct {
	Severity Severity `json:"severity"`
	Code     string   `json:"code"`
	Path     string   `json:"path,omitempty"`
	Message  string   `json:"message"`
}

func (d Diagnostic) String() string {

	where := ""
	if d.Path != "" {
		where = " [" + d.Path + "]"
	}
	return fmt.Sprintf("%s: %s%s: %s", d.Code, where, d.Severity, d.Message)

}
