package service

import (
	"strings"

	"si-pesona-backend/internal/apperror"
)

// Role helpers are shared by all document modules. Authorization for
// ownership still lives in each service because every module has its own
// relation to the current employee.

func isAdmin(role string) bool {
	return strings.EqualFold(strings.TrimSpace(role), "admin")
}

func isOperator(role string) bool {
	return strings.EqualFold(strings.TrimSpace(role), "operator")
}

func isPimpinan(role string) bool {
	return strings.EqualFold(strings.TrimSpace(role), "pimpinan")
}

func isPegawai(role string) bool {
	return strings.EqualFold(strings.TrimSpace(role), "pegawai")
}

func canPublishRole(role string) bool {
	return isAdmin(role) || isOperator(role)
}

func canMutateDraftRole(role string) bool {
	return isAdmin(role) || isOperator(role) || isPegawai(role)
}

func canReadAllRole(role string) bool {
	return isAdmin(role) || isOperator(role) || isPimpinan(role)
}

func requirePublishRole(role string) error {
	if !canPublishRole(role) {
		return apperror.ErrForbidden
	}
	return nil
}

func requireDraftMutationRole(role string) error {
	if !canMutateDraftRole(role) {
		return apperror.ErrForbidden
	}
	return nil
}

func requirePimpinanNotMutating(role string) error {
	if isPimpinan(role) {
		return apperror.ErrForbidden
	}
	return nil
}
