package app

import (
	"reflect"
	"testing"

	"github.com/sethdotfm/sode/internal/logstore"
)

// The Communication Log gives the reason that the review gives, and a reader below Administrator gets the count only.
func TestImportRowSaysWhyAnItemStayedOut(t *testing.T) {
	a := userApp(t, false)
	defer startLog(t, a)()
	items := []importItem{{Key: "Desk", Name: "Desk", Kept: "its key is not in the file"}, {Key: "x", Name: "x", Refused: "it is not valid"}, {Key: "y", Name: "y", Refused: "it is not valid"}}
	a.recordImport(Actor{Kind: actorUser, Name: "Ada"}, importReplace, &importPlan{Categories: map[string]*importCat{catAPIClients: {Items: items}}}, nil, "")
	e := importRow(t, a)
	want := []logstore.ImportLeft{{Count: 1, Kept: true, Why: "its key is not in the file"}, {Count: 2, Why: "it is not valid"}}
	if c := e.Save.Import.Categories[0]; c.Kept != 0 || !reflect.DeepEqual(c.Left, want) {
		t.Fatalf("row %+v", c)
	}
	low := forReader([]logstore.Sent{e}, false)[0].Save.Import.Categories[0].Left
	if low[0] != (logstore.ImportLeft{Count: 1, Kept: true}) || low[1] != (logstore.ImportLeft{Count: 2}) {
		t.Errorf("a Trusted user reads %+v", low)
	}
	if e.Save.Import.Categories[0].Left[0].Why == "" {
		t.Error("the stored row lost its reason")
	}
}
