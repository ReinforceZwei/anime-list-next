package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("pbc_3318608420")
		if err != nil {
			return err
		}

		if err := collection.Fields.AddMarshaledJSONAt(-1, []byte(`{
			"hidden": false,
			"id": "bool3918472650",
			"name": "attachSeasonTag",
			"presentable": false,
			"required": false,
			"system": false,
			"type": "bool"
		}`)); err != nil {
			return err
		}

		if err := app.Save(collection); err != nil {
			return err
		}

		// Bool columns default to false. Season tags are on unless the user opts out.
		records, err := app.FindAllRecords("userPreferences")
		if err != nil {
			return err
		}
		for _, rec := range records {
			rec.Set("attachSeasonTag", true)
			if err := app.Save(rec); err != nil {
				return err
			}
		}
		return nil
	}, func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("pbc_3318608420")
		if err != nil {
			return err
		}

		collection.Fields.RemoveById("bool3918472650")

		return app.Save(collection)
	})
}
