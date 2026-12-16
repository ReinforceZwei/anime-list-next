package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(func(app core.App) error {
		seasonsCol := core.NewBaseCollection("seasons", "pbcseasons00001")
		readable(seasonsCol)
		seasonsCol.Fields.Add(
			&core.TextField{Name: "key", Required: true, Min: 6, Max: 6, Pattern: `^[0-9]{6}$`},
			&core.TextField{Name: "label", Presentable: true},
			&core.TextField{Name: "source"},
			&core.TextField{Name: "sourceUrl"},
			&core.NumberField{Name: "declaredCount", OnlyInt: true},
			&core.JSONField{Name: "categoryCounts"},
			&core.NumberField{Name: "mainCount", OnlyInt: true},
			&core.NumberField{Name: "footerCount", OnlyInt: true},
			&core.TextField{Name: "contentHash"},
			&core.TextField{Name: "etag"},
			&core.TextField{Name: "lastModified"},
			&core.DateField{Name: "lastCheckedAt"},
			&core.DateField{Name: "lastChangedAt"},
			&core.SelectField{Name: "status", Values: []string{"ok", "failed", "not_published"}},
			&core.NumberField{Name: "failureCount", OnlyInt: true},
			&core.TextField{Name: "lastError", Max: 2000},
			&core.NumberField{Name: "needsReviewCount", OnlyInt: true},
		)
		seasonsCol.AddIndex("idx_seasons_key", true, "key", "")
		if err := app.Save(seasonsCol); err != nil {
			return err
		}

		entries := core.NewBaseCollection("seasonEntries", "pbcseasonentr01")
		readable(entries)
		entries.Fields.Add(
			&core.RelationField{Name: "season", Required: true, CollectionId: seasonsCol.Id, CascadeDelete: true, MaxSelect: 1},
			&core.TextField{Name: "entryKey", Required: true, Max: 500},
			&core.TextField{Name: "marker"},
			&core.NumberField{Name: "order", OnlyInt: true},
			&core.SelectField{Name: "group", Values: []string{"main", "footer"}},
			&core.TextField{Name: "category"},
			&core.TextField{Name: "tags"},
			&core.TextField{Name: "footerKind"},
			&core.TextField{Name: "titleCn", Presentable: true},
			&core.TextField{Name: "titleJp"},
			&core.TextField{Name: "broadcast"},
			&core.TextField{Name: "broadcastExtra"},
			&core.TextField{Name: "staff", Max: 20000},
			&core.TextField{Name: "cast", Max: 20000},
			&core.JSONField{Name: "links"},
			&core.FileField{
				Name:      "cover",
				MaxSelect: 1,
				MaxSize:   8 << 20,
				MimeTypes: []string{"image/jpeg", "image/png", "image/webp", "image/gif"},
				Thumbs:    []string{"300x0"},
			},
			&core.TextField{Name: "coverSourceUrl"},
			&core.TextField{Name: "coverHash"},
			&core.NumberField{Name: "bgmId", OnlyInt: true},
			&core.TextField{Name: "bgmNameCn"},
			&core.TextField{Name: "synopsis", Max: 20000},
			&core.SelectField{Name: "enrichmentStatus", Values: []string{"pending", "ok", "failed", "nomatch"}},
			&core.DateField{Name: "enrichedAt"},
			&core.SelectField{Name: "tmdbMediaType", Values: []string{"tv", "movie"}},
			&core.NumberField{Name: "tmdbId", OnlyInt: true},
			&core.NumberField{Name: "tmdbSeasonNumber", OnlyInt: true},
			&core.SelectField{Name: "matchStatus", Values: []string{"auto", "confirmed", "manual", "none", "rejected"}},
			&core.SelectField{Name: "matchOrigin", Values: []string{"auto", "user", "memory"}},
			&core.NumberField{Name: "confidence"},
			&core.JSONField{Name: "candidates"},
			&core.DateField{Name: "matchedAt"},
			&core.SelectField{Name: "state", Values: []string{"active", "missing"}},
			&core.DateField{Name: "missingSince"},
			&core.SelectField{Name: "changeKind", Values: []string{"new", "changed", "missing"}},
		)
		entries.AddIndex("idx_season_entries_key", true, "season, entryKey", "")
		if err := app.Save(entries); err != nil {
			return err
		}

		runs := core.NewBaseCollection("seasonRuns", "pbcseasonruns001")
		readable(runs)
		runs.Fields.Add(
			&core.TextField{Name: "seasonKey", Required: true, Max: 6},
			&core.SelectField{Name: "trigger", Values: []string{"cron", "manual"}},
			&core.SelectField{Name: "outcome", Values: []string{"updated", "unchanged", "not_published", "failed"}},
			&core.DateField{Name: "startedAt"},
			&core.DateField{Name: "finishedAt"},
			&core.NumberField{Name: "httpStatus", OnlyInt: true},
			&core.TextField{Name: "error", Max: 2000},
			&core.JSONField{Name: "counts"},
			&core.JSONField{Name: "changes"},
		)
		runs.AddIndex("idx_season_runs_started", false, "startedAt", "")
		if err := app.Save(runs); err != nil {
			return err
		}

		memory := core.NewBaseCollection("seasonMatchMemory", "pbcseasonmemory1")
		memory.Fields.Add(
			&core.NumberField{Name: "bgmId", Required: true, OnlyInt: true},
			&core.SelectField{Name: "tmdbMediaType", Values: []string{"tv", "movie"}},
			&core.NumberField{Name: "tmdbId", OnlyInt: true},
			&core.NumberField{Name: "tmdbSeasonNumber", OnlyInt: true},
			&core.SelectField{Name: "matchStatus", Values: []string{"manual", "confirmed"}},
			&core.TextField{Name: "seasonKey", Max: 6},
			&core.TextField{Name: "titleCn"},
		)
		memory.AddIndex("idx_season_memory_bgm", true, "bgmId", "")
		return app.Save(memory)
	}, func(app core.App) error {
		for _, name := range []string{"seasonEntries", "seasonRuns", "seasonMatchMemory", "seasons"} {
			collection, err := app.FindCollectionByNameOrId(name)
			if err != nil {
				return err
			}
			if err := app.Delete(collection); err != nil {
				return err
			}
		}
		return nil
	})
}

func readable(collection *core.Collection) {
	rule := "@request.auth.id != \"\""
	collection.ListRule = &rule
	collection.ViewRule = &rule
}
