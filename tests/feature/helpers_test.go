package feature_test

import (
	"net/url"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"autobudget/actions"
	"autobudget/models"
)

func form(pairs ...string) url.Values {
	values := url.Values{}
	for i := 0; i+1 < len(pairs); i += 2 {
		values.Set(pairs[i], pairs[i+1])
	}

	return values
}

func laravelEnv(env map[string]string) laraveltest.Option {
	return laraveltest.Env(env)
}

// createLogin is someone signed in to a household of their own, with nothing in it.
func createLogin(c *laraveltest.Client) (*models.User, error) {
	household := models.Household{Name: "Elsewhere", Timezone: "UTC"}
	if err := model.Create(c.Context(), &household); err != nil {
		return nil, err
	}
	user, err := actions.CreateLogin(c.Context(), household.ID, "Elsewhere", "someone@elsewhere.test", "password")

	return &user, err
}
