package accounts

import "context"

// RunUser exposes run for tests in package accounts_test.
func RunUser(ctx context.Context, c *Client, cmd string, u *User) error {
	var o userObject
	err := run(ctx, c, cmd, &o)
	*u = o.convert()
	return err
}
