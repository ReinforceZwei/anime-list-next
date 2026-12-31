package hooks

import (
	"database/sql"
	"errors"
	"fmt"
	"log"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

const devSeedName = "Dev"

// SeedDevUser ensures a known local account exists for `go run` development.
// It resets that account's password on every seed so auto-login stays reliable.
func SeedDevUser(app core.App, email, password string) error {
	if email == "" || password == "" {
		return fmt.Errorf("dev seed email and password are required")
	}

	user, err := app.FindAuthRecordByEmail("users", email)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	if user == nil {
		collection, err := app.FindCollectionByNameOrId("users")
		if err != nil {
			return err
		}
		user = core.NewRecord(collection)
		user.SetEmail(email)
		user.Set("name", devSeedName)
		user.SetVerified(true)
		user.SetPassword(password)
		if err := app.Save(user); err != nil {
			return fmt.Errorf("create dev seed user: %w", err)
		}
	} else {
		user.SetVerified(true)
		user.SetPassword(password)
		if user.GetString("name") == "" {
			user.Set("name", devSeedName)
		}
		if err := app.Save(user); err != nil {
			return fmt.Errorf("update dev seed user: %w", err)
		}
	}

	if err := ensureDevPreferences(app, user.Id); err != nil {
		return err
	}

	log.Printf("dev seed user ready: %s / %s", email, password)
	return nil
}

func ensureDevPreferences(app core.App, userId string) error {
	_, err := app.FindFirstRecordByFilter(
		"userPreferences",
		"userId = {:userId}",
		dbx.Params{"userId": userId},
	)
	if err == nil {
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	collection, err := app.FindCollectionByNameOrId("userPreferences")
	if err != nil {
		return err
	}
	prefs := core.NewRecord(collection)
	prefs.Set("userId", userId)
	if err := app.Save(prefs); err != nil {
		return fmt.Errorf("create dev seed preferences: %w", err)
	}
	return nil
}
