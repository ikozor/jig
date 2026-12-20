package app

import "github.com/ikozor/jig/admin"

func listVendors(c *admin.Ctx) error {
	return c.Text(200, "Vendors")
}

func showVendor(c *admin.Ctx) error {
	if c.Param("id") == "" {
		return c.NotFound()
	}
	return c.Text(200, "Vendor "+c.Param("id"))
}

func deleteVendor(c *admin.Ctx) error {
	return c.Redirect("/admin/vendors")
}
