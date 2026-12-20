package app

import "github.com/ikozor/jig/public"

func home(c *public.Ctx) error {
	return c.Text(200, "Welcome to Hidden Palace")
}
