package hooks

import (
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

type UsersHooks struct {
	disableRegister   bool
	allowDevSeedEmail string
}

func NewUsersHooks(disableRegister bool, allowDevSeedEmail string) *UsersHooks {
	return &UsersHooks{
		disableRegister:   disableRegister,
		allowDevSeedEmail: allowDevSeedEmail,
	}
}

// Register binds user-related hooks to the app.
// When registration is disabled, it only allows the first user to be created
// and rejects any subsequent registration attempts.
// The local go-run seed user is exempt so DISABLE_REGISTER does not block it.
func (h *UsersHooks) Register(app core.App) {
	app.OnRecordCreate("users").BindFunc(func(e *core.RecordEvent) error {
		if !h.disableRegister {
			return e.Next()
		}
		if h.allowDevSeedEmail != "" && e.Record.Email() == h.allowDevSeedEmail {
			return e.Next()
		}

		total, err := e.App.CountRecords("users", nil)
		if err != nil {
			return err
		}
		if total > 0 {
			return apis.NewForbiddenError("Registration is disabled.", nil)
		}
		return e.Next()
	})
}
