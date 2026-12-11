package datetime

import (
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
)

// conditionISO is the wire form a Condition stores a date in — the layout the
// predicate evaluator parses — independent of the locale layout the field
// displays.
const conditionISO = "2006-01-02"

// The Condition's Date value segment is a bare DateField. inputs cannot import
// this package (it imports inputs), so it is installed from here.
func init() {
	inputs.RegisterConditionDateEditor(newConditionDate)
}

func newConditionDate(id, iso string, invalid bool, commit func(string)) core.Widget {
	f := NewDateField(id)
	f.UseCellVariant()
	if t, err := time.Parse(conditionISO, iso); err == nil {
		f.SetValue(t)
	}
	f.SetError(invalid)
	f.SubscribeChanged(func(t time.Time) {
		f.SetError(false)
		if t.IsZero() {
			commit("")
			return
		}
		commit(t.Format(conditionISO))
	})
	return f
}
