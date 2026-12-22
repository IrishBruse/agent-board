// Package app composes the board model and the native desktop interface.
package app

import (
	"fmt"
	"os"
	"sync/atomic"

	"github.com/IrishBruse/agent-board/internal/command"
	"github.com/IrishBruse/agent-board/internal/desktop"
	"github.com/IrishBruse/agent-board/internal/project"
	"github.com/IrishBruse/agent-board/internal/session"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func Run() error {
	mygoSetAppName()
	if !requestSingleInstanceLock() {
		return nil
	}

	store, initialWS, initial, err := openBoardDesktop()
	if err != nil {
		return err
	}
	if len(os.Args) > 1 {
		storeCLI, _, _, err := openBoardCLI()
		if err != nil {
			return err
		}
		return command.Run(os.Args[1:], storeCLI, os.Stdout)
	}

	initialID := ""
	initialTitle := "Agent Board"
	if initial != nil {
		initialID = initial.ID
		initialTitle = initial.Name
	}

	var refreshBoard func()
	var shownProjectID atomic.Value // string ID of the project shown in the UI
	shownProjectID.Store(initialID)

	mygo.App.OnSecondInstance(func(args []string, workingDir string) {
		runForwardedCommand(args, workingDir, store, &shownProjectID, refreshBoard)
		mygo.App.Show()
		mygo.App.Focus()
	})
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:  "Agent Board",
			Width:  1440,
			Height: 920,
			Content: ui.View(func() {
				ws := ui.NewSignal(initialWS)
				activeID := ui.NewSignal(initialID)
				title := ui.NewSignal(initialTitle)
				projects := ui.NewSignalFunc([]project.Meta(nil), desktop.ProjectMetaEqual)

				reloadProjects := func() {
					c := ui.Current()
					go func() {
						list, err := project.List()
						c.Post(func() {
							if err == nil {
								projects.Set(list)
							}
						})
					}()
				}

				activateProject := func(id string) {
					if id == "" || id == activeID.Peek() {
						return
					}
					c := ui.Current()
					go func() {
						p, err := project.ByID(id)
						if err != nil {
							return
						}
						nextWS, err := project.OpenSyncWorkspace(p)
						if err != nil {
							return
						}
						inner, err := loadBoardStore(p, nextWS)
						if err != nil {
							return
						}
						c.Post(func() {
							ws.Set(nextWS)
							store.Set(inner)
							activeID.Set(p.ID)
							title.Set(p.Name)
							shownProjectID.Store(p.ID)
							_ = session.SetLastProjectID(p.ID)
							if refreshBoard != nil {
								refreshBoard()
							}
							reloadProjects()
						})
					}()
				}

				onAddProject := func() {
					c := ui.Current()
					go func() {
						paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
							Directory: true,
							Title:     "Choose project directory",
						})
						if err != nil || len(paths) == 0 {
							return
						}
						p, err := project.Open(paths[0])
						if err != nil {
							return
						}
						c.Post(func() { activateProject(p.ID) })
					}()
				}

				connectRemote := func() error {
					w := ws.Get()
					if w == nil {
						return fmt.Errorf("sync workspace is not available")
					}
					synced, err := desktop.NewSyncedStore(w)
					if err != nil {
						return err
					}
					store.Set(synced)
					if w := ws.Get(); w != nil {
						ws.Set(w)
					}
					if refreshBoard != nil {
						refreshBoard()
					}
					return nil
				}

				ui.Effect(reloadProjects)
				loadSettings := func() (desktop.ProjectSettings, error) {
					p, err := project.ByID(activeID.Peek())
					if err != nil {
						return desktop.ProjectSettings{}, err
					}
					return desktop.ProjectSettings{
						Name:         p.Name,
						KeyPrefix:    p.KeyPrefix,
						UsesRepoFile: p.UsesRepoConfig(),
					}, nil
				}
				saveSettings := func(name, keyPrefix string) error {
					id := activeID.Peek()
					p, err := project.ByID(id)
					if err != nil {
						return err
					}
					if err := p.SaveSettings(name, keyPrefix); err != nil {
						return err
					}
					inner, err := loadBoardStore(p, ws.Peek())
					if err != nil {
						return err
					}
					store.Set(inner)
					title.Set(p.Name)
					if refreshBoard != nil {
						refreshBoard()
					}
					reloadProjects()
					return nil
				}
				disconnectRemote := func() error {
					w := ws.Peek()
					if w == nil {
						return fmt.Errorf("sync workspace is not available")
					}
					if err := w.ClearRemote(); err != nil {
						return err
					}
					p, err := project.ByID(activeID.Peek())
					if err != nil {
						return err
					}
					inner, err := loadBoardStore(p, w)
					if err != nil {
						return err
					}
					store.Set(inner)
					if refreshBoard != nil {
						refreshBoard()
					}
					return nil
				}

				desktop.BoardView(store, ws, title, activeID, projects, activateProject, onAddProject, connectRemote, loadSettings, saveSettings, disconnectRemote, func(refresh func()) {
					refreshBoard = refresh
				})()
			}),
		})
	})
	return mygo.App.Run()
}

func runForwardedCommand(args []string, workingDir string, ui *desktop.StoreSwitch, shownProjectID *atomic.Value, refreshBoard func()) {
	shownID, _ := shownProjectID.Load().(string)
	cmdStore, sameAsUI, err := storeForForwardedCommand(workingDir, ui, shownID)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	if err := command.Run(args, cmdStore, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return
	}
	if sameAsUI && refreshBoard != nil {
		refreshBoard()
	}
}

func mygoSetAppName() { mygo.App.SetName("AgentBoard") }

func requestSingleInstanceLock() bool { return mygo.App.RequestSingleInstanceLock() }
