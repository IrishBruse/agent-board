// Package app composes the board model and the native desktop interface.
package app

import (
	"fmt"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/IrishBruse/agent-board/internal/board"
	"github.com/IrishBruse/agent-board/internal/command"
	"github.com/IrishBruse/agent-board/internal/desktop"
	"github.com/IrishBruse/agent-board/internal/project"
	"github.com/IrishBruse/agent-board/internal/syncboard"
)

func Run() error {
	mygoSetAppName()
	if !requestSingleInstanceLock() {
		return nil
	}

	store, initialWS, initial, err := openBoard()
	if err != nil {
		return err
	}
	if len(os.Args) > 1 {
		return command.Run(os.Args[1:], store, os.Stdout)
	}

	var refreshBoard func()

	mygo.App.OnSecondInstance(func(args []string, _ string) {
		runCommand(args, store, refreshBoard)
		mygo.App.Show()
		mygo.App.Focus()
	})
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Agent Board",
			Width:   1440,
			Height:  920,
			Content: ui.View(func() {
				ws := ui.NewSignal(initialWS)
				activeID := ui.NewSignal(initial.ID)
				title := ui.NewSignal(initial.Name)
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

func runCommand(args []string, store *desktop.StoreSwitch, refreshBoard func()) {
	if err := command.Run(args, store, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	if refreshBoard != nil {
		refreshBoard()
	}
}

func openBoard() (*desktop.StoreSwitch, *syncboard.Dir, *project.Project, error) {
	start, err := project.ResolveRoot("")
	if err != nil {
		return desktop.NewStoreSwitch(board.NewMemoryStore()), nil, nil, nil
	}
	p, err := project.Open(start)
	if err != nil {
		return desktop.NewStoreSwitch(board.NewMemoryStore()), nil, nil, err
	}
	ws, err := project.OpenSyncWorkspace(p)
	if err != nil {
		return desktop.NewStoreSwitch(board.NewMemoryStore()), nil, p, err
	}
	inner, err := loadBoardStore(p, ws)
	if err != nil {
		return desktop.NewStoreSwitch(board.NewMemoryStore()), nil, p, err
	}
	return desktop.NewStoreSwitch(inner), ws, p, nil
}

func mygoSetAppName() { mygo.App.SetName("AgentBoard") }

func requestSingleInstanceLock() bool { return mygo.App.RequestSingleInstanceLock() }