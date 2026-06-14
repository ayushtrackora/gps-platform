package auth

import "context"

type Service interface {
	ValidateIMEI(
		ctx context.Context,
		imei string,
	) error
}
