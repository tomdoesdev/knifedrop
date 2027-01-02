package design

import (
	"os"
	"testing"

	"knifedrop/internal/check"
)

// Neither card costs health. A sweep has no selected target, but it can
// kill both enemies while the single strike would leave both alive.
func TestTrialCountsTheWholeLine(t *testing.T) {
	r, _, err := Open(os.DirFS("../../testdata/core"), start, `{
		enemies={{id="warrior"},{id="warrior"}}, deck={"tap","sweep"}, hand={"tap","sweep"},
		add={cards={tap={name="Tap",cost="any",art="jab",damage=14,block=14},
			sweep={name="Sweep",cost="any",art="jab",damage=16,to="enemies"}}}}`)
	check.NoError(t, err)
	c, err := best(r)
	check.NoError(t, err)
	check.ErrorIf(t, c.Source != r.View().Combat.Hand[1].ID, "missed the winning sweep: %+v", c)
}
