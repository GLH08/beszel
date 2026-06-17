package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

// Adds a global "monitors" collection holding latency-test (ping) targets that
// the hub pushes to all agents. Targets are global (shared by all systems),
// like Nezha probe targets.
func init() {
	m.Register(func(app core.App) error {
		col := core.NewBaseCollection("monitors")
		// any authenticated user can manage ping targets (shared globally)
		rule := types.Pointer("@request.auth.id != \"\"")
		col.ListRule = rule
		col.ViewRule = rule
		col.CreateRule = rule
		col.UpdateRule = rule
		col.DeleteRule = rule
		col.Fields.Add(&core.TextField{
			Id:       "monitors_name",
			Name:     "name",
			Required: true,
			Max:      100,
		})
		col.Fields.Add(&core.TextField{
			Id:       "monitors_host",
			Name:     "host",
			Required: true,
			Max:      255,
		})
		col.Fields.Add(&core.NumberField{
			Id:      "monitors_port",
			Name:    "port",
			Min:     types.Pointer(1.0),
			Max:     types.Pointer(65535.0),
			OnlyInt: true,
		})
		col.Fields.Add(&core.BoolField{Id: "monitors_enabled", Name: "enabled"})
		// created/updated autodate fields — needed so the frontend can sort by "created"
		col.Fields.Add(&core.AutodateField{Id: "monitors_created", Name: "created", OnCreate: true})
		col.Fields.Add(&core.AutodateField{Id: "monitors_updated", Name: "updated", OnCreate: true, OnUpdate: true})
		col.AddIndex("idx_monitors_host_port", false, "`host`, `port`", "")
		return app.Save(col)
	}, func(app core.App) error {
		return nil
	})
}
