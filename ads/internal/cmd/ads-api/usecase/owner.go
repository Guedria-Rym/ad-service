package usecase

import (
	"context"
	"errors"
	"fmt"

	adsdao "github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/dao"
	"github.mpi-internal.com/leboncoin/backend-hiring-assessment/ads/internal/cmd/ads-api/domain"
	usersclient "github.mpi-internal.com/leboncoin/backend-hiring-assessment/users/pkg"
	usersapi "github.mpi-internal.com/leboncoin/backend-hiring-assessment/users/pkg/api"
)

// ensureOwnerExists checks with the identity service that ownerID is a known user. Users live in another service, so
// the database cannot enforce it with a foreign key. It fails with adsdao.ErrUnknownOwner when the user does not
// exist, and with any other error when the identity service cannot tell.
func ensureOwnerExists(ctx context.Context, userClient usersclient.UserClient, ownerID domain.UserID) error {
	if _, err := userClient.GetUserByID(ctx, ownerID); err != nil {
		if errors.Is(err, usersapi.ErrNotFound) {
			return fmt.Errorf("%w: %s", adsdao.ErrUnknownOwner, ownerID)
		}

		return fmt.Errorf("unable to check the owner %s: %w", ownerID, err)
	}

	return nil
}
