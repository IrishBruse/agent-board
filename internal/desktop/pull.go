package desktop

import (
	"fmt"

	"github.com/IrishBruse/agent-board/internal/syncboard"
	"github.com/egoist/mygo/ui"
)

func runConnectorPull(ws *syncboard.Dir, reloadBoard func(), setNote func(string)) {
	if ws == nil {
		setNote("No sync workspace.")
		return
	}
	if !ws.HasRemote() {
		setNote("Connect a remote in Push… first.")
		return
	}
	c := ui.Current()
	setNote("Pulling…")
	go func() {
		err := ws.FetchAndPull()
		c.Post(func() {
			if err != nil {
				setNote(err.Error())
				return
			}
			reloadBoard()
			up, err := ws.LoadUpstream()
			if err != nil {
				setNote("Pulled issues into the board.")
				return
			}
			setNote(fmt.Sprintf("Pulled %d issue(s) into the board.", len(up.Cards)))
		})
	}()
}
