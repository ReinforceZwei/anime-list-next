package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("pbc_1266763266")
		if err != nil {
			return err
		}

		// Optional Bangumi subject id. Not unique: one TMDb title can be shared
		// by several Bangumi entries, and the other way around.
		if err := collection.Fields.AddMarshaledJSONAt(-1, []byte(`{
			"hidden": false,
			"id": "number1847293650",
			"max": null,
			"min": null,
			"name": "bangumiId",
			"onlyInt": true,
			"presentable": false,
			"required": false,
			"system": false,
			"type": "number"
		}`)); err != nil {
			return err
		}

		return app.Save(collection)
	}, func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("pbc_1266763266")
		if err != nil {
			return err
		}

		collection.Fields.RemoveById("number1847293650")

		return app.Save(collection)
	})
}
