package campaign

import _ "embed"
import "encoding/json"

// Definition is the ordered campaign catalog, independent of the editor's
// level list (which also includes tests and local maps).
type Definition struct {
	ID     string
	Name   string
	Levels []string
}

//go:embed catalog.json
var catalogData []byte

var Catalog = func() []Definition {

	var definitions []Definition
	if err := json.Unmarshal(catalogData, &definitions); err != nil {
		panic(err)
	}
	return definitions

}()

func (d Definition) Fresh() Progress {

	p := DefaultProgress()
	p.CampaignID = d.ID
	p.Order = append([]string(nil), d.Levels...)
	p.LevelID = p.Order[0]
	return p

}
