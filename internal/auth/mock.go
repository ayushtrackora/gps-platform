package auth

import "context"

type Mock struct{}

func (m *Mock) ValidateIMEI(
	ctx context.Context,
	imei string,
) error {
	return nil
}

// Later this becomes:

// TimescaleDBAuth
// RedisAuth
// RESTAuth
