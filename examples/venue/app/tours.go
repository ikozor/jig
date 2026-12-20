package app

import "github.com/ikozor/jig/public"

// tourForm shows the multi-step tour request form.
func tourForm(c *public.Ctx) error {
	return c.Text(200, "Request a tour")
}

// requestTour handles a submitted tour request.
func requestTour(c *public.Ctx) error {
	return c.Redirect("/tours/thanks")
}
