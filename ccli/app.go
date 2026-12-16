package ccli

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"github.com/suruiran/cube"
)

type Action func(ctx context.Context, cli *CliReader) error

type Group struct {
	name    string
	actions map[string]Action
}

func NewGroup(name string) *Group {
	return &Group{name: name}
}

func (g *Group) RegisterWithName(fn Action, name string) *Group {
	if g.actions == nil {
		g.actions = map[string]Action{}
	}
	g.actions[name] = fn
	return g
}

func (g *Group) Register(fn Action) *Group {
	return g.RegisterWithName(fn, cube.FuncName(fn))
}

type App struct {
	groups map[string]*Group
}

func NewApp() *App { return &App{} }

func (app *App) Register(group *Group) *App {
	if app.groups == nil {
		app.groups = map[string]*Group{}
	}
	app.groups[group.name] = group
	return app
}

func (app *App) Run(ctx context.Context) error {
	cli := NewCliReader()

	group_names := slices.Collect(maps.Keys(app.groups))
	if len(group_names) < 1 {
		return fmt.Errorf("empty groups")
	}
	slices.Sort(group_names)

	group_name := cli.StringWithOpts("Group Name", &ReadStringOpts{Enums: group_names})
	group := app.groups[group_name]
	if group == nil {
		return fmt.Errorf("group %s not found", group_name)
	}

	action_names := slices.Collect(maps.Keys(group.actions))
	if len(action_names) < 1 {
		return fmt.Errorf("empty actions")
	}
	slices.Sort(action_names)

	action_name := cli.StringWithOpts("Action Name", &ReadStringOpts{Enums: action_names})
	action := group.actions[action_name]
	if action == nil {
		return fmt.Errorf("action %s not found", action_name)
	}
	return action(ctx, cli)
}
